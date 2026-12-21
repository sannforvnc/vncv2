package main

import (
	"context"
	"github.com/jackc/pgx/v5"
	"net/http"
	"strings"
)

// Only verified sandbox payments enter this function, under the order row lock.
func settle(ctx context.Context, tx pgx.Tx, id string) error {
	var owner, kind, title string
	var days *int
	var amount int64
	e := tx.QueryRow(ctx, "select owner_id,kind,title,days,amount from orders where id=$1 and not live", id).Scan(&owner, &kind, &title, &days, &amount)
	if e != nil {
		return e
	}
	if _, e = tx.Exec(ctx, "insert into invoices(order_id) values($1)", id); e != nil {
		return e
	}
	if kind == "topup" {
		e = post(ctx, tx, owner, id, kind, amount)
	} else {
		// Historical orders without a duration require manual review.
		state := "review"
		if days != nil {
			_, e = tx.Exec(ctx, "insert into subscriptions(order_id,expires) values($1,now()+make_interval(days=>$2))", id, *days)
			if e != nil {
				return e
			}
			if _, e = tx.Exec(ctx, `insert into commissions(order_id,owner_id,amount,available)
 select id,affiliate,reward,now()+make_interval(days=>hold_days) from orders where id=$1 and affiliate is not null and reward>0`, id); e != nil {
				return e
			}
			state = "sandbox"
		}
		_, e = tx.Exec(ctx, "insert into provisioning_jobs(order_id,state) values($1,$2)", id, state)
	}
	if e != nil {
		return e
	}
	return notify(ctx, tx, owner, "Pembayaran uji diterima: "+title)
}
func notify(ctx context.Context, tx pgx.Tx, owner, msg string) error {
	_, e := tx.Exec(ctx, "insert into notifications(owner_id,body) values($1,$2)", owner, msg)
	return e
}
func post(ctx context.Context, tx pgx.Tx, owner, id, kind string, amount int64) error {
	if _, e := tx.Exec(ctx, "insert into wallets(owner_id) values($1) on conflict do nothing", owner); e != nil {
		return e
	}
	tag, e := tx.Exec(ctx, "update wallets set balance=balance+$2 where owner_id=$1 and balance+$2>=0", owner, amount)
	if e != nil {
		return e
	}
	if tag.RowsAffected() != 1 {
		return invalid
	}
	_, e = tx.Exec(ctx, "insert into wallet_transactions(owner_id,order_id,kind,amount) values($1,$2,$3,$4)", owner, id, kind, amount)
	return e
}
func business(r *http.Request, u user) (any, error) {
	ctx := r.Context()
	switch r.Method + " " + r.URL.Path {
	case "GET /api/wallet":
		return rows(ctx, "select coalesce((select balance from wallets where owner_id=$1),0) as balance", u.ID)
	case "GET /api/ledger":
		return rows(ctx, "select order_id,kind,amount,created from wallet_transactions where owner_id=$1 order by id desc", u.ID)
	case "GET /api/notifications":
		return rows(ctx, "select body,created from notifications where owner_id=$1 order by id desc limit 50", u.ID)
	case "GET /api/tickets":
		return rows(ctx, "select id,body,reply from support_tickets where owner_id=$1 order by id desc", u.ID)
	case "GET /api/admin/tickets":
		return rows(ctx, "select * from support_tickets order by id desc")
	case "GET /api/admin/accounts":
		return rows(ctx, "select * from provider_accounts order by priority,service")
	case "GET /api/admin/analytics":
		return rows(ctx, `select title,count(*) filter(where status='paid') sales,
 coalesce(sum(amount) filter(where status='paid'),0)::bigint revenue,
 coalesce(sum(cost) filter(where status='paid'),0)::bigint cost,
 coalesce(sum(fee),0)::bigint fees,coalesce(sum(reward) filter(where status='paid'),0)::bigint commissions,
 coalesce(sum(amount) filter(where status='refunded'),0)::bigint refunds
 from orders where not live and kind<>'topup' and status in ('paid','refunded') group by title`)
	}
	if r.Method != "POST" {
		return nil, invalid
	}
	tx, e := db.Begin(ctx)
	if e != nil {
		return nil, e
	}
	defer tx.Rollback(ctx)
	var x struct {
		Order, ID, Body, Service string
		Ticket, Priority         int
		Limit, Safety            *int
		Region                   *string
		Enabled                  bool
		Price                    int64
		Days                     int
	}
	if read(r, &x) != nil {
		return nil, invalid
	}
	detail := M{"order": x.Order}
	switch r.URL.Path {
	case "/api/tickets", "/api/admin/tickets":
		if strings.TrimSpace(x.Body) == "" || len(x.Body) > 4000 {
			return nil, invalid
		}
		if u.admin() && r.URL.Path == "/api/admin/tickets" {
			var owner string
			e = tx.QueryRow(ctx, "update support_tickets set reply=$1 where id=$2 and reply is null returning owner_id", x.Body, x.Ticket).Scan(&owner)
			if e == nil {
				e = notify(ctx, tx, owner, "Tim dukungan menjawab tiket Anda.")
			}
		} else {
			e = tx.QueryRow(ctx, "insert into support_tickets(owner_id,body) values($1,$2) returning id", u.ID, x.Body).Scan(&x.Ticket)
		}
		detail = M{"ticket": x.Ticket}
	case "/api/admin/accounts":
		if u.Role != "superadmin" {
			return nil, invalid
		}
		detail = M{"service": x.Service, "enabled": x.Enabled, "priority": x.Priority, "limit": x.Limit, "safety": x.Safety, "region": x.Region}
		e = tx.QueryRow(ctx, "update provider_accounts set enabled=$1,priority=$2,allocation_limit=coalesce($4,allocation_limit),safety=coalesce($5,safety),region_filter=coalesce($6,region_filter) where service=$3 returning service", x.Enabled, x.Priority, x.Service, x.Limit, x.Safety, x.Region).Scan(&x.Service)
	case "/api/admin/refund":
		if !u.admin() {
			return nil, invalid
		}
		var owner, status string
		var amount int64
		e = tx.QueryRow(ctx, "select owner_id,amount,status from orders where id=$1 and not live and kind='purchase' for update", x.Order).Scan(&owner, &amount, &status)
		if e != nil {
			return nil, invalid
		}
		if status == "refunded" {
			return nil, nil
		}
		if status != "paid" {
			return nil, invalid
		}
		tag, e2 := tx.Exec(ctx, "update subscriptions set revoked=true where order_id=$1 and not revoked", x.Order)
		if e2 != nil {
			return nil, e2
		}
		if tag.RowsAffected() != 1 {
			return nil, invalid
		}
		var renewed bool
		if e = tx.QueryRow(ctx, "select exists(select from orders where parent=$1)", x.Order).Scan(&renewed); e != nil || renewed {
			return nil, invalid
		}
		if e = cancelCommission(ctx, tx, x.Order); e != nil {
			return nil, e
		}
		if e = post(ctx, tx, owner, x.Order, "refund", amount); e != nil {
			return nil, e
		}
		if _, e = tx.Exec(ctx, "update orders set status='refunded' where id=$1", x.Order); e != nil {
			return nil, e
		}
		if _, e = tx.Exec(ctx, "update provisioning_jobs set state='revoked' where order_id=$1", x.Order); e != nil {
			return nil, e
		}
		if _, e = tx.Exec(ctx, "update products set stock=stock+1,version=version+1 where id=(select product from orders where id=$1)", x.Order); e != nil {
			return nil, e
		}
		e = notify(ctx, tx, owner, "Refund dikreditkan ke saldo uji.")
	case "/api/automatic":
		if !x.Enabled {
			e = tx.QueryRow(ctx, `update subscriptions s set agreed_price=null,agreed_days=null from orders o where s.order_id=o.id and o.id=$1 and o.owner_id=$2 returning o.id`, x.Order, u.ID).Scan(&x.Order)
		} else {
			e = tx.QueryRow(ctx, `update subscriptions s set agreed_price=$3, agreed_days=$4 from orders o join products p on p.id=o.product
 where s.order_id=o.id and o.id=$1 and o.owner_id=$2 and o.status='paid' and not o.live and not s.revoked and s.expires>now()
 and p.status='published' and quote(p,o.owner_id)=$3 and p.days=$4 and $3>=p.floor_price returning o.id`, x.Order, u.ID, x.Price, x.Days).Scan(&x.Order)
		}
		detail["enabled"] = x.Enabled
		detail["price"] = x.Price
		detail["days"] = x.Days
	case "/api/renew":
		var days int
		var price int64
		e = tx.QueryRow(ctx, `select p.days,quote(p,o.owner_id)
 from orders o join subscriptions s on s.order_id=o.id join products p on p.id=o.product

 where o.id=$1 and o.owner_id=$2 and o.status='paid' and not o.live and not s.revoked and s.expires>now()
 and p.status='published' and quote(p,o.owner_id)>=p.floor_price for update of o,s for share of p`, x.Order, u.ID).Scan(&days, &price)
		if e != nil || price <= 0 || price != x.Price || len(x.ID) != 36 {
			return nil, invalid
		}
		e = extend(ctx, tx, u.ID, x.Order, x.ID, price, days)
		detail["renewal"] = x.ID
	default:
		return nil, invalid
	}
	if e == pgx.ErrNoRows {
		return nil, invalid
	}
	if e != nil {
		return nil, e
	}
	return nil, audit(ctx, tx, u, r.URL.Path, detail)
}

func extend(ctx context.Context, tx pgx.Tx, owner, parent, id string, price int64, days int) error {
	var e error
	tag, e2 := tx.Exec(ctx, `insert into orders(id,owner_id,product,title,amount,cost,fee,status,live,kind,parent,days)
 select $1,o.owner_id,p.id,p.title,$2,p.cost,0,'paid',false,'renewal',o.id,$3 from orders o join products p on p.id=o.product where o.id=$4 on conflict do nothing`, id, price, days, parent)
	if e2 != nil {
		return e2
	}
	if tag.RowsAffected() == 0 {
		var same bool
		if e = tx.QueryRow(ctx, "select exists(select from orders where id=$1 and parent=$2 and owner_id=$3)", id, parent, owner).Scan(&same); e != nil || !same {
			return invalid
		}
		return nil
	}
	if e = post(ctx, tx, owner, id, "renewal", -price); e != nil {
		return e
	}
	if _, e = tx.Exec(ctx, "insert into invoices(order_id) values($1)", id); e != nil {
		return e
	}
	if _, e = tx.Exec(ctx, "update subscriptions set expires=expires+make_interval(days=>$1) where order_id=$2", days, parent); e != nil {
		return e
	}
	e = notify(ctx, tx, owner, "Masa aktif simulasi diperpanjang.")
	return e
}
