package main

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"github.com/jackc/pgx/v5"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

func discounted(amount, percent int64) int64 { return amount - amount*percent/100 }
func checkout(r *http.Request, u user) (any, error) {
	ctx := r.Context()
	var input struct {
		Expected                   *int64
		ID, Name, Coupon, Referral string
		Product, Version           int
		Topup                      int64
	}
	if read(r, &input) != nil || strings.TrimSpace(input.Name) == "" || len(input.Name) > 120 || len(input.ID) != 36 {
		return nil, invalid
	}
	var paused bool
	if db.QueryRow(ctx, "select paused from integration_controls where service='Fintar'").Scan(&paused) != nil || paused {
		return nil, invalid
	}
	conf, e := current(ctx, "Fintar")
	if e != nil || !strings.HasPrefix(conf.Key, "ft_test_") {
		return nil, invalid
	}
	tx, e := db.Begin(ctx)
	if e != nil {
		return nil, e
	}
	defer tx.Rollback(ctx)
	// Serialize retries with the same request key.
	if _, e = tx.Exec(ctx, "select pg_advisory_xact_lock(hashtextextended($1,0))", input.ID); e != nil {
		return nil, e
	}
	var previous *string
	e = tx.QueryRow(ctx, "select checkout from orders where id=$1 and owner_id=$2 and coalesce(product,0)=$3 and status='pending' and ($4::bigint=0 or amount=$4)", input.ID, u.ID, input.Product, input.Topup).Scan(&previous)
	if e == nil {
		if previous == nil {
			return nil, invalid
		}
		return M{"url": *previous}, nil
	}
	if e != pgx.ErrNoRows {
		return nil, e
	}
	var title string
	var cost, floor, amount int64
	if input.Topup != 0 {
		if input.Product != 0 || input.Coupon != "" || input.Referral != "" || input.Topup < 10000 || input.Topup > 10000000 {
			return nil, invalid
		}
		title = "Saldo sandbox"
		amount = input.Topup
		_, e = tx.Exec(ctx, "insert into orders(id,owner_id,title,amount,cost,live,kind) values($1,$2,$3,$4,0,false,'topup')", input.ID, u.ID, title, amount)
		if e != nil {
			return nil, e
		}
	} else {
		var days int
		var category string
		e = tx.QueryRow(ctx, "select title,cost,floor_price,quote(p,$3),days,category from products p where id=$1 and version=$2 and stock>0 and status='published' for update", input.Product, input.Version, u.ID).Scan(&title, &cost, &floor, &amount, &days, &category)
		if e != nil {
			return nil, invalid
		}
		if category == "J2ME" && (!emulatorEnabled || docker(ctx, nil, "image", "inspect", emulatorImage) != nil) {
			return nil, invalid
		}
		if input.Expected != nil && *input.Expected != amount {
			return nil, invalid
		}
		if input.Coupon != "" {
			var pct int64
			e = tx.QueryRow(ctx, "update coupons set remaining=remaining-1 where code=$1 and expires>now() and remaining>0 returning percent", input.Coupon).Scan(&pct)
			if e != nil {
				return nil, invalid
			}
			amount = discounted(amount, pct)
		}
		if amount < floor || amount <= 0 {
			return nil, invalid
		}
		// Commit the price and inventory before contacting the gateway.
		_, e = tx.Exec(ctx, "insert into orders(id,owner_id,product,title,amount,cost,coupon,live,days,category) values($1,$2,$3,$4,$5,$6,nullif($7,''),false,$8,$9)", input.ID, u.ID, input.Product, title, amount, cost, input.Coupon, days, category)
		if e != nil {
			return nil, e
		}
		if input.Referral != "" {
			if e = refer(ctx, tx, input.ID, input.Referral); e != nil {
				return nil, e
			}
		}
		_, e = tx.Exec(ctx, "update products set stock=stock-1,version=version+1 where id=$1", input.Product)
		if e != nil {
			return nil, e
		}
	}
	var reference string
	if e = tx.QueryRow(ctx, "select merchant_ref from orders where id=$1", input.ID).Scan(&reference); e != nil {
		return nil, e
	}
	if e = tx.Commit(ctx); e != nil {
		return nil, e
	}
	var out gatewayOrder
	payload := M{"merchant_ref": reference, "external_id": input.ID, "description": title, "customer": M{"name": input.Name, "email": u.Email}, "order_items": []M{{"name": title, "quantity": 1, "price": amount}}, "payment_methods": []string{"qris"}}
	e = request(ctx, payments, conf.Key, input.ID, payload, &out)
	if e != nil || !out.matches(input.ID, reference, amount) {
		return nil, invalid
	}
	if e = bind(ctx, input.ID, out); e != nil {
		return nil, e
	}
	return M{"url": out.URL}, nil
}

type gatewayOrder struct {
	ID, External_id, Merchant_ref, Currency string
	Amount                                  int64
	Livemode                                *bool
	URL                                     string `json:"checkout_url"`
}

func (o gatewayOrder) matches(id, ref string, amount int64) bool {
	return o.ID != "" && o.External_id == id && o.Merchant_ref == ref && o.Currency == "IDR" && o.Livemode != nil && !*o.Livemode && o.Amount == amount && strings.HasPrefix(o.URL, "https://api.fintar.id/p/")
}
func bind(ctx context.Context, id string, o gatewayOrder) error {
	tag, e := db.Exec(ctx, "update orders set payment_id=$1,checkout=$2,check_after=now() where id=$3 and status='pending' and payment_id is null and not live", o.ID, o.URL, id)
	if e != nil {
		return e
	}
	if tag.RowsAffected() != 1 {
		return invalid
	}
	return nil
}

// A lost response must not lead to a second create request.
func recoverMapping(ctx context.Context) error {
	var id, ref string
	var amount int64
	e := db.QueryRow(ctx, `update orders set check_after=now()+interval '2 minutes'
 where id=(select id from orders where status='pending' and not live and payment_id is null and merchant_ref is not null and check_after<=now()
 order by check_after limit 1 for update skip locked) returning id,merchant_ref,amount`).Scan(&id, &ref, &amount)
	if e == pgx.ErrNoRows {
		return nil
	}
	if e != nil {
		return e
	}
	c, e := current(ctx, "Fintar")
	if e != nil {
		return e
	}
	var list struct {
		Data     []gatewayOrder
		Has_more bool
	}
	q := url.Values{"external_id": {id}, "merchant_ref": {ref}}
	if e = request(ctx, payments+"?"+q.Encode(), c.Key, "", nil, &list); e != nil {
		return e
	}
	if list.Has_more || len(list.Data) != 1 || !list.Data[0].matches(id, ref, amount) {
		return invalid
	}
	return bind(ctx, id, list.Data[0])
}
func verified(raw []byte, header, secret string, now int64) bool {
	var stamp string
	var signatures []string
	for _, part := range strings.Split(header, ",") {
		k, v, _ := strings.Cut(strings.TrimSpace(part), "=")
		if k == "t" {
			stamp = v
		} else if k == "v1" {
			signatures = append(signatures, v)
		}
	}
	t, e := strconv.ParseInt(stamp, 10, 64)
	if e != nil || t < now-300 || t > now+300 || secret == "" {
		return false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(stamp + "."))
	mac.Write(raw)
	for _, sig := range signatures {
		b, e := hex.DecodeString(sig)
		if e == nil && hmac.Equal(mac.Sum(nil), b) {
			return true
		}
	}
	return false
}
func webhook(r *http.Request) error {
	ctx := r.Context()
	raw, e := io.ReadAll(r.Body)
	if e != nil {
		return invalid
	}
	conf, e := current(ctx, "Fintar")
	if e != nil || !verified(raw, r.Header.Get("Fintar-Signature-V1"), conf.Secret, time.Now().Unix()) {
		return invalid
	}
	var ev struct {
		ID, Type string
		Livemode *bool
		Data     paymentData
	}
	if json.Unmarshal(raw, &ev) != nil || ev.ID == "" || ev.Livemode == nil || *ev.Livemode || ev.Data.Currency != "IDR" {
		return invalid
	}
	return applyPayment(ctx, ev.ID, ev.Type, ev.Data)
}

type paymentData struct {
	External_id, Payment_request_id, Currency, Status string
	Amount                                            int64
	Fee                                               *int64
}

func applyPayment(ctx context.Context, eventID, kind string, d paymentData) error {
	if d.Amount <= 0 || (d.Fee != nil && *d.Fee < 0) || d.External_id == "" || d.Payment_request_id == "" || d.Currency != "IDR" {
		return invalid
	}
	if (kind == "payment.expired" && d.Status != "expired") || (kind == "payment.failed" && d.Status != "failed") || (kind == "payment.paid" && d.Status != "succeeded") {
		return invalid
	}
	tx, e := db.Begin(ctx)
	if e != nil {
		return e
	}
	defer tx.Rollback(ctx)
	var status string
	e = tx.QueryRow(ctx, "select status from orders where id=$1 and payment_id=$2 and amount=$3 and not live for update", d.External_id, d.Payment_request_id, d.Amount).Scan(&status)
	if e == pgx.ErrNoRows {
		return invalid
	}
	if e != nil {
		return e
	}
	tag, e := tx.Exec(ctx, "insert into payment_events(id,order_id,kind) values($1,$2,$3) on conflict do nothing", eventID, d.External_id, kind)
	if e != nil {
		return e
	}
	if tag.RowsAffected() == 0 {
		return nil
	}
	if kind == "payment.paid" && d.Status == "succeeded" && status != "paid" && status != "refunded" {
		if status == "pending" {
			e = settle(ctx, tx, d.External_id)
		} else {
			d.Status = "review"
		}
		if e == nil {
			_, e = tx.Exec(ctx, "update orders set status=$1,fee=$2 where id=$3", map[string]string{"succeeded": "paid", "review": "review"}[d.Status], d.Fee, d.External_id)
		}
	} else if status == "pending" && (kind == "payment.expired" || kind == "payment.failed") {
		e = release(ctx, tx, d.External_id, kind)
	}
	if e != nil {
		return e
	}
	return tx.Commit(ctx)
}

func release(ctx context.Context, tx pgx.Tx, id, state string) error {
	var product *int
	var coupon *string
	e := tx.QueryRow(ctx, "update orders set status=$1 where id=$2 and status='pending' returning product,coupon", state, id).Scan(&product, &coupon)
	if e != nil {
		return e
	}
	_, e = tx.Exec(ctx, "update products set stock=stock+1,version=version+1 where id=$1", product)
	if e == nil && coupon != nil {
		_, e = tx.Exec(ctx, "update coupons set remaining=remaining+1 where code=$1", *coupon)
	}
	return e
}

// Only release sandbox attempts that never delivered a checkout URL.
func recoverAttempt(ctx context.Context) error {
	tx, e := db.Begin(ctx)
	if e != nil {
		return e
	}
	defer tx.Rollback(ctx)
	var id string
	e = tx.QueryRow(ctx, "select id from orders where not live and status='pending' and checkout is null and created<now()-interval '10 minutes' order by created limit 1 for update skip locked").Scan(&id)
	if e == pgx.ErrNoRows {
		return nil
	}
	if e != nil {
		return e
	}
	if e = release(ctx, tx, id, "unconfirmed"); e != nil {
		return e
	}
	return tx.Commit(ctx)
}
func worker(ctx context.Context) {
	tick := time.NewTicker(15 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			failed := recoverMapping(ctx) != nil
			if recoverAttempt(ctx) != nil {
				failed = true
			}
			if reconcile(ctx) != nil {
				failed = true
			}
			pulse(ctx, "checkout", !failed)
			if emulatorEnabled {
				pulse(ctx, "emulator", reap(ctx) == nil)
			}
			if failed {
				slog.Error("checkout recovery failed")
			}
		}
	}
}

// Reserve a polling window without holding a database lock during HTTP.
func reconcile(ctx context.Context) error {
	var id, requestID string
	e := db.QueryRow(ctx, `update orders set check_after=now()+interval '2 minutes'
 where id=(select id from orders where status='pending' and not live and payment_id is not null and check_after<=now()
 order by check_after limit 1 for update skip locked) returning id,payment_id`).Scan(&id, &requestID)
	if e == pgx.ErrNoRows {
		return nil
	}
	if e != nil {
		return e
	}
	c, e := current(ctx, "Fintar")
	if e != nil {
		return e
	}
	var p struct {
		paymentData
		ID       string
		Livemode *bool
	}
	if e = request(ctx, payments+"/"+url.PathEscape(requestID), c.Key, "", nil, &p); e != nil {
		return e
	}
	if p.Livemode == nil || *p.Livemode || p.ID != requestID || p.External_id != id || p.Currency != "IDR" {
		return invalid
	}
	if p.Status == "pending" {
		return nil
	}
	kind := map[string]string{"succeeded": "payment.paid", "failed": "payment.failed", "expired": "payment.expired"}[p.Status]
	if kind == "" {
		return invalid
	}
	p.Payment_request_id = requestID
	return applyPayment(ctx, "poll:"+requestID+":"+p.Status, kind, p.paymentData)
}
