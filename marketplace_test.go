package main

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func signed(raw string, ts int64) string {
	mac := hmac.New(sha256.New, []byte("synthetic-signing-secret"))
	fmt.Fprintf(mac, "%d.%s", ts, raw)
	return fmt.Sprintf("t=%d,v1=00,v1=%x", ts, mac.Sum(nil))
}
func TestSignature(t *testing.T) {
	h := signed("{}", 1000)
	if !verified([]byte("{}"), h, "synthetic-signing-secret", 1300) || verified([]byte("{}"), h, "synthetic-signing-secret", 1301) || verified([]byte("{ }"), h, "synthetic-signing-secret", 1000) {
		t.Fatal("signature check")
	}
}

func testSession(level string) string {
	payload := fmt.Sprintf(`{"sub":%q,"aal":%q}`, buyer, level)
	return "fixture." + base64.RawURLEncoding.EncodeToString([]byte(payload)) + ".fixture"
}

type mockAPI struct{}

const owner = "20000000-0000-4000-8000-000000000001"
const buyer = "20000000-0000-4000-8000-000000000002"

func (mockAPI) RoundTrip(r *http.Request) (*http.Response, error) {
	var body string
	switch r.URL.Host + r.URL.Path {
	case "mock.test/auth/v1/settings":
		body = `{"external":{"email":true}}`
	case "mock.test/auth/v1/user":
		token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if token == testSession("aal1") || token == testSession("aal2") {
			body = fmt.Sprintf(`{"id":%q,"email":"a@example.test","email_confirmed_at":"2026-01-01","factors":[{"factor_type":"totp","status":"verified","id":"authenticator"}]}`, buyer)
			break
		}
		body = fmt.Sprintf(`{"id":%q,"email":"a@example.test","email_confirmed_at":"2026-01-01"}`, strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
	case "login.microsoftonline.com/" + owner + "/oauth2/v2.0/token":
		if r.FormValue("grant_type") != "client_credentials" {
			return nil, invalid
		}
		body = `{"access_token":"synthetic-azure"}`
	case "management.azure.com/subscriptions/" + buyer + "/providers/Microsoft.Compute/virtualMachines":
		if r.Header.Get("Authorization") != "Bearer synthetic-azure" {
			return nil, invalid
		}
		body = `{"value":[{},{}]}`
	case "ecs.ap-southeast-1.aliyuncs.com/":
		if r.URL.Query().Get("Action") != "DescribeInstances" || r.URL.Query().Get("Signature") == "" {
			return nil, invalid
		}
		body = `{"TotalCount":13}`
	case "ec2.us-east-1.amazonaws.com/":
		if !strings.HasPrefix(r.Header.Get("Authorization"), "AWS4-HMAC-SHA256") || r.FormValue("Action") != "DescribeInstances" {
			return nil, invalid
		}
		body = `<DescribeInstancesResponse><reservationSet><item><instancesSet><item><instanceState><name>running</name></instanceState></item><item><instanceState><name>terminated</name></instanceState></item></instancesSet></item></reservationSet>`
		if r.FormValue("NextToken") == "" {
			body += "<nextToken>page2</nextToken>"
		}
		body += "</DescribeInstancesResponse>"
	case "api.civo.com/v2/quota":
		body = `{"instance_count_limit":8,"instance_count_usage":3,"cpu_core_limit":12,"cpu_core_usage":7,"default_user_email_address":"redact@example.test"}`
	case "api.linode.com/v4/linode/instances":
		body = `{"results":11}`
	case "api.vultr.com/v2/instances":
		body = `{"meta":{"total":9}}`
	case "api.upcloud.com/1.3/account":
		body = `{"account":{"credits":20.5,"resource_limits":{"cores":8}}}`
	case "api.digitalocean.com/v2/account":
		body = fmt.Sprintf(`{"account":{"droplet_limit":10,"status":"active","uuid":%q}}`, r.Header.Get("Authorization"))
	case "api.digitalocean.com/v2/sizes":
		body = `{"sizes":[{"slug":"small","price_monthly":6,"vcpus":1,"memory":1024,"disk":25,"available":true,"regions":["sgp1"]}],"meta":{"total":1}}`
	case "api.digitalocean.com/v2/images":
		body = `{"images":[{"slug":"linux","public":true,"min_disk_size":12,"regions":["sgp1"],"status":"available"}],"meta":{"total":1}}`
	case "api.digitalocean.com/v2/droplets":
		body = `{"meta":{"total":4}}`
	case "api.smtp2go.com/v3/email/send":
		if r.Header.Get("X-Smtp2go-Api-Key") == "rejected" {
			body = `{"data":{"succeeded":0,"failed":1}}`
			break
		}
		if r.Header.Get("X-Smtp2go-Api-Key") != "smtp-fixture" {
			return nil, invalid
		}
		body = `{"data":{"succeeded":1,"failed":0}}`
	case "api.fintar.id/v1/transactions/payreq_mock":
		body = `{"id":"payreq_mock","livemode":false,"external_id":"30000000-0000-4000-8000-000000000001","amount":21600,"currency":"IDR","status":"succeeded"}`
	case "api.fintar.id/v1/transactions":
		body = "{}"
		if r.Method == "POST" {
			var in struct {
				Merchant_ref, External_id string
				Order_items               []struct{ Price int }
			}
			if json.NewDecoder(r.Body).Decode(&in) != nil || in.Merchant_ref == "" || len(in.Order_items) != 1 {
				return nil, invalid
			}
			id := "payreq_mock"
			if strings.HasPrefix(in.External_id, "40000000") {
				id = "payreq_concurrent"
			}
			if strings.HasSuffix(in.External_id, "003") {
				id = "payreq_top"
			}
			if strings.HasPrefix(in.External_id, "60000000") {
				id = "payreq_" + in.External_id
			}
			if strings.HasSuffix(in.External_id, "099") {
				return nil, invalid
			}
			data, _ := json.Marshal(M{"id": id, "external_id": in.External_id, "merchant_ref": in.Merchant_ref, "amount": in.Order_items[0].Price, "currency": "IDR", "livemode": false, "checkout_url": "https://api.fintar.id/p/mock"})
			body = string(data)
		} else if q := r.URL.Query(); q.Get("external_id") != "" {
			data, _ := json.Marshal(M{"data": []M{{"id": "payreq_recovered", "external_id": q.Get("external_id"), "merchant_ref": q.Get("merchant_ref"), "amount": 12345, "currency": "IDR", "livemode": false, "checkout_url": "https://api.fintar.id/p/recovered"}}})
			body = string(data)
		}
	default:
		return nil, invalid
	}
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
}
func TestMarketplace(t *testing.T) {
	if os.Getenv("ZETA_TEST") != "1" {
		t.Skip("requires disposable local zeta_test")
	}
	ctx := t.Context()
	var e error
	name := os.Getenv("ZETA_TEST_DB")
	if name == "" {
		name = "zeta_test"
	}
	if !strings.HasPrefix(name, "zeta_test") || strings.Trim(name, "abcdefghijklmnopqrstuvwxyz0123456789_") != "" {
		t.Fatal("invalid database name")
	}
	db, e = pgxpool.New(ctx, "postgres:///"+name+"?host=/var/run/postgresql&search_path=zeta,public")
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	t.Setenv("MASTER_KEY_BASE64", base64.StdEncoding.EncodeToString(make([]byte, 32)))
	client.Transport = mockAPI{}
	authURL = "https://mock.test"
	anon = "synthetic"
	exec := func(q string) {
		t.Helper()
		if _, e := db.Exec(ctx, q); e != nil {
			t.Fatal(e)
		}
	}
	var empty bool
	if e = db.QueryRow(ctx, "select not exists(select from auth.users) and not exists(select from settings)").Scan(&empty); e != nil || !empty {
		t.Fatal("use a fresh disposable zeta_test database")
	}

	exec(fmt.Sprintf("insert into auth.users values('%s'),('%s');insert into profiles(id,role,level) values('%s','superadmin',null),('%s','customer','Gold')", owner, buyer, owner, buyer))
	// Supabase Auth and ZetaCloud assign roles independently. The installer's
	// lookup must use the ZetaCloud role and require a confirmed email.
	if _, err := installerOwner(ctx, db, owner); err == nil {
		t.Fatal("installer accepted an unconfirmed owner")
	}
	exec(fmt.Sprintf("update auth.users set role='authenticated', email_confirmed_at=now() where id in ('%s','%s')", owner, buyer))
	exec(fmt.Sprintf("update auth.users set email='owner@example.test' where id='%s'", owner))
	if u, err := installerOwner(ctx, db, owner); err != nil || u.ID != owner || u.Role != "superadmin" || u.Email != "owner@example.test" {
		t.Fatalf("installer owner lookup failed: %v", err)
	}
	if _, err := installerOwner(ctx, db, buyer); err == nil {
		t.Fatal("installer accepted a confirmed customer as owner")
	}
	exec(fmt.Sprintf("update auth.users set email=null where id='%s'", owner))
	if u, err := installerOwner(ctx, db, owner); err != nil || u.Email != "" {
		t.Fatalf("installer rejected a confirmed owner with a null email: %v", err)
	}

	call := func(id, path string, v any, status int) string {
		t.Helper()
		b, _ := json.Marshal(v)
		method := "POST"
		if v == nil {
			method = "GET"
		}
		r := httptest.NewRequest(method, "/api/"+path, bytes.NewReader(b))
		r.Header.Set("Authorization", "Bearer "+id)
		if path == "webhook" {
			r.Header.Set("Fintar-Signature-V1", signed(string(b), time.Now().Unix()))
		}
		w := httptest.NewRecorder()
		api(w, r)
		if w.Code != status {
			t.Fatalf("%s status %d: %s", path, w.Code, w.Body.String())
		}
		return w.Body.String()
	}
	call(testSession("aal1"), "me", nil, 401)
	call(testSession("aal1"), "orders", nil, 401)
	call(testSession("aal2"), "me", nil, 200)
	call(testSession("aal2"), "admin/accounts", nil, 403)

	call(buyer, "admin/products", nil, 403)
	if !strings.Contains(call(buyer, "me", nil, 200), buyer) {
		t.Fatal("expected canonical profile UUID")
	}
	for _, account := range []string{"a", "b"} {
		call(owner, "admin/settings", M{"service": "DigitalOcean", "account": account, "key": "mock-ocean" + account}, 200)
	}
	trial := M{"id": "50000000-0000-4000-8000-000000000001", "plan": "small", "region": "sgp1", "image": "linux"}
	call(buyer, "admin/capacity", nil, 403)
	call(owner, "admin/capacity", trial, 422)
	for n, account := range []string{"a", "b"} {
		call(owner, "admin/accounts", M{"service": "DigitalOcean:" + account, "priority": n, "enabled": true, "region": "sgp1", "limit": 2, "safety": 5}, 200)
	}
	trial["image"] = "unavailable"
	call(owner, "admin/capacity", trial, 422)
	trial["image"] = "linux"
	for range 2 {
		if !strings.Contains(call(owner, "admin/capacity", trial, 200), "DigitalOcean:a") {
			t.Fatal("preferred account")
		}
	}
	checkCapacity(t)
	call(owner, "admin/capacity", M{"id": trial["id"]}, 200)
	exec("update resource_reservations set created=now()-interval '2 hours', expires=now()-interval '1 hour'")
	exec("update provider_accounts set synced=now()-interval '11 minutes'")
	trial["id"] = "50000000-0000-4000-8000-000000000002"
	call(owner, "admin/capacity", trial, 422)
	exec("update provider_accounts set synced=now()")
	call(owner, "admin/capacity", trial, 200)
	call(owner, "admin/capacity", M{"id": trial["id"]}, 200)
	call(owner, "admin/settings", M{"service": "Fintar", "key": "ft_test_mock", "secret": "synthetic-signing-secret"}, 200)
	p := M{"category": "Digital", "title": "Test", "price": 30000, "cost": 15000, "floor_price": 20000, "stock": 1, "days": 30, "status": "published"}
	call(owner, "admin/product", p, 200)
	var product int
	if e = db.QueryRow(ctx, "select id from products where title='Test'").Scan(&product); e != nil {
		t.Fatal(e)
	}
	call(owner, "admin/coupon", M{"code": "SALE", "percent": 10, "remaining": 1, "expires": time.Now().Add(time.Hour)}, 200)
	id := "30000000-0000-4000-8000-000000000001"
	input := M{"id": id, "product": product, "version": 1, "coupon": "SALE", "name": "Sandbox", "price": 1}
	call(buyer, "checkout", input, 422)
	delete(input, "price")
	ctl := M{"service": "Fintar", "version": 1, "action": "pause"}
	call(buyer, "admin/integration", ctl, 403)
	call(owner, "admin/integration", ctl, 200)
	call(buyer, "checkout", input, 422)
	ctl["action"] = "test"
	call(owner, "admin/integration", ctl, 200)
	call(buyer, "checkout", input, 422)
	ctl["action"] = "resume"
	call(owner, "admin/integration", ctl, 200)
	call(buyer, "checkout", input, 200)
	call(buyer, "checkout", input, 200)
	input["id"] = "30000000-0000-4000-8000-000000000002"
	call(buyer, "checkout", input, 422)
	exec("update orders set check_after=now()")
	if e = reconcile(ctx); e != nil {
		t.Fatal(e)
	}
	event := M{"type": "payment.paid", "id": "evt_test", "livemode": false, "data": M{"currency": "IDR", "amount": 21600, "external_id": id, "payment_request_id": "payreq_mock", "status": "succeeded"}}
	call("", "webhook", event, 200)
	call("", "webhook", event, 200)
	issue := M{"order": id, "code": "TEST-ZetaItem"}
	call(buyer, "admin/delivery", issue, 403)
	call(owner, "admin/delivery", issue, 200)
	call(owner, "admin/delivery", issue, 422)
	for _, body := range []string{call(owner, "admin/logs", nil, 200), call(buyer, "orders", nil, 200), call(owner, "admin/orders", nil, 200)} {
		if strings.Contains(body, "TEST-ZetaItem") {
			t.Fatal("code in metadata")
		}
	}
	claim := M{"order": id}
	call(owner, "claim", claim, 422)
	if !strings.Contains(call(buyer, "claim", claim, 200), "TEST-ZetaItem") {
		t.Fatal("missing delivery")
	}
	call(buyer, "claim", claim, 422)
	call(owner, "admin/delivery", issue, 422)
	p["id"] = product
	p["version"] = 2
	p["price"] = 45000
	p["stock"] = 0
	call(owner, "admin/product", p, 200)
	catalog := call("", "products", nil, 200)
	if strings.Contains(catalog, "cost") || !strings.Contains(catalog, "45000") {
		t.Fatal(catalog)
	}
	var ok bool
	e = db.QueryRow(ctx, "select (select count(*) from provisioning_jobs)=1 and (select amount from orders)=21600 and (select remaining from coupons)=0 and (select count(*) from settings)=3").Scan(&ok)
	if e != nil || !ok {
		t.Fatal("inconsistent order", e)
	}
	exec(fmt.Sprintf("insert into orders(id,owner_id,product,title,amount,cost,live,created) values(gen_random_uuid(),'%s',%d,'stale',45000,15000,false,now()-interval '1 hour')", buyer, product))
	if e = recoverAttempt(ctx); e != nil {
		t.Fatal(e)
	}
	if e = db.QueryRow(ctx, "select stock=1 from products where title='Test'").Scan(&ok); e != nil || !ok {
		t.Fatal("stock recovery", e)
	}

	exec("update provider_accounts set check_after=now()")
	if e = syncDue(ctx); e != nil {
		t.Fatal(e)
	}
	pulse(ctx, "provider", true)
	call(owner, "admin/monitor", nil, 200)
	call(buyer, "admin/domains", nil, 403)
	call(owner, "admin/sync", M{"service": "DigitalOcean:a"}, 200)
	call(owner, "admin/accounts", M{"service": "DigitalOcean:a", "enabled": false, "priority": 7}, 200)
	call(owner, "admin/sync", M{"service": "DigitalOcean:a"}, 422)
	call(buyer, "tickets", M{"body": "Need support"}, 200)
	call(owner, "admin/tickets", M{"ticket": 1, "body": "Answered"}, 200)
	if !strings.Contains(call(buyer, "tickets", nil, 200), "Answered") || strings.Contains(call(owner, "tickets", nil, 200), "Answered") {
		t.Fatal("ticket visibility")
	}
	if !strings.Contains(call(buyer, "orders", nil, 200), "36000") {
		t.Fatal("renewal price")
	}
	renew := M{"order": id, "price": 36000, "id": "30000000-0000-4000-8000-000000000004"}
	call(buyer, "renew", renew, 422)
	top := "30000000-0000-4000-8000-000000000003"
	call(buyer, "checkout", M{"id": top, "name": "Test", "topup": 50000}, 200)
	event["id"] = "evt_top"
	event["data"] = M{"currency": "IDR", "amount": 50000, "external_id": top, "payment_request_id": "payreq_top", "status": "succeeded"}
	call("", "webhook", event, 200)
	call("", "webhook", event, 200)
	call(owner, "renew", renew, 422)
	call(buyer, "renew", renew, 200)
	call(buyer, "renew", renew, 200)
	call(owner, "admin/refund", M{"order": id}, 422)
	if !strings.Contains(call(buyer, "wallet", nil, 200), "14000") {
		t.Fatal("incorrect renewal debit")
	}
	call(owner, "admin/analytics", nil, 200)
	if e = db.QueryRow(ctx, "select reported_fee is null and net is null from profit_report where id=$1", id).Scan(&ok); e != nil || !ok {
		t.Fatal("unknown fee", e)
	}
	review := M{"order": id, "status": "paid", "gateway": 500, "operations": 100, "extra": 200, "tax": 300, "recovered": 0}
	call(buyer, "admin/costs", review, 403)
	call(owner, "admin/costs", review, 200)
	call(owner, "admin/costs", review, 422)
	if !strings.Contains(call(owner, "admin/costs", nil, 200), `"net":5500`) {
		t.Fatal("net after fees")
	}
	exec(fmt.Sprintf("insert into orders(id,owner_id,product,title,amount,cost,live,status) values('30000000-0000-4000-8000-000000000005','%s',%d,'refund',5000,2000,false,'paid');insert into subscriptions(order_id,expires) values('30000000-0000-4000-8000-000000000005',now())", buyer, product))
	refund := M{"order": "30000000-0000-4000-8000-000000000005"}
	call(buyer, "admin/refund", refund, 403)
	call(owner, "admin/refund", refund, 200)
	call(owner, "admin/refund", refund, 200)
	if !strings.Contains(call(buyer, "wallet", nil, 200), "19000") {
		t.Fatal("duplicate refund")
	}
	if e = db.QueryRow(ctx, "select (select count(*) from invoices)=3 and (select count(*) from wallet_transactions)=3 and (select count(*) from subscriptions where expires>now()+interval '59 days')=1").Scan(&ok); e != nil || !ok {
		t.Fatal("ledger invariant", e)
	}

	smtp := M{"service": "SMTP2GO", "sender": "test@example.test", "key": "smtp-fixture"}
	call(owner, "admin/settings", smtp, 200)
	if e = processEmail(ctx); e != nil {
		t.Fatal(e)
	}
	call(buyer, "tickets", M{"body": "Second"}, 200)
	call(owner, "admin/tickets", M{"ticket": 2, "body": "Second reply"}, 200)
	smtpCtl := M{"service": "SMTP2GO", "action": "pause", "version": 1}
	call(owner, "admin/integration", smtpCtl, 200)
	if e = processEmail(ctx); e != nil {
		t.Fatal(e)
	}
	if e = db.QueryRow(ctx, "select exists(select from email_queue where not testing and state='queued' and attempts=0)").Scan(&ok); e != nil || !ok {
		t.Fatal("pause must preserve queue", e)
	}
	smtpCtl["action"] = "resume"
	call(owner, "admin/integration", smtpCtl, 200)
	if e = processEmail(ctx); e != nil {
		t.Fatal(e)
	}
	smtp["key"] = "rejected"
	call(owner, "admin/settings", smtp, 200)
	for range 5 {
		exec("update email_queue set next_run=now() where state='queued'")
		if e = processEmail(ctx); e != nil {
			t.Fatal(e)
		}
	}
	c, e := current(ctx, "SMTP2GO")
	if e != nil || c.Key != "smtp-fixture" {
		t.Fatal("failed rotation replaced active credential")
	}
	if e = db.QueryRow(ctx, "select count(*) filter(where state='accepted')=2 and count(*) filter(where state='dead')=1 from email_queue").Scan(&ok); e != nil || !ok {
		t.Fatal("retry policy", e)
	}
	call(buyer, "admin/email", nil, 403)
	call(owner, "admin/email", nil, 200)
	// 16 competing sandbox customers' requests for one available sale.
	exec("update products set stock=1,version=10,price=27000 where title='Test'")
	results := make(chan int, 16)
	for i := range 16 {
		go func() {
			b, _ := json.Marshal(M{"id": fmt.Sprintf("40000000-0000-4000-8000-%012d", i+10), "product": product, "version": 10, "name": "Load"})
			r := httptest.NewRequest("POST", "/api/checkout", bytes.NewReader(b))
			w := httptest.NewRecorder()
			r.Header.Set("Authorization", "Bearer "+buyer)
			api(w, r)
			results <- w.Code
		}()
	}
	successes := 0
	for range 16 {
		switch code := <-results; code {
		case 200:
			successes++
		case 422:
		default:
			t.Errorf("checkout status %d", code)
		}
	}
	if successes != 1 {
		t.Fatalf("concurrent checkouts succeeded: %d", successes)
	}
	var winner string
	if e = db.QueryRow(ctx, "select id from orders where payment_id='payreq_concurrent'").Scan(&winner); e != nil {
		t.Fatal(e)
	}
	event["id"] = "evt_concurrent"
	event["data"] = M{"currency": "IDR", "amount": 21600, "external_id": winner, "payment_request_id": "payreq_concurrent", "status": "succeeded"}
	call("", "webhook", event, 200)
	call("", "webhook", event, 200)
	if e = db.QueryRow(ctx, "select count(*)=1 from invoices where order_id=$1", winner).Scan(&ok); e != nil || !ok {
		t.Fatal("webhook purchase", e)
	}
	exec("update email_queue set state='sending',next_run=now()-interval '3 minutes' where state='queued'")
	if e = processEmail(ctx); e != nil {
		t.Fatal(e)
	}
	if e = db.QueryRow(ctx, "select count(*)=1 from email_queue where state='uncertain'").Scan(&ok); e != nil || !ok {
		t.Fatal("ambiguous delivery", e)
	}
	lost := "30000000-0000-4000-8000-000000000099"
	call(buyer, "checkout", M{"id": lost, "name": "Test", "topup": 12345}, 422)
	exec("update orders set check_after=now() where status='pending'")
	if e = recoverMapping(ctx); e != nil {
		t.Fatal(e)
	}
	if !strings.Contains(call(buyer, "orders", nil, 200), "/p/recovered") {
		t.Fatal("missing payment mapping")
	}
	for _, name := range []string{"Civo", "Linode", "Vultr", "UpCloud"} {
		call(owner, "admin/settings", M{"service": name, "account": "test", "key": "fixture-only"}, 200)
		call(owner, "admin/sync", M{"service": name + ":test"}, 200)
	}
	for name, region := range map[string]string{"AWS": "us-east-1", "Alibaba Cloud": "ap-southeast-1", "Microsoft Azure": ""} {
		call(owner, "admin/settings", M{"service": name, "account": "sample", "region": region, "key": owner, "secret": "test-only", "tenant": owner, "subscription": buyer}, 200)
		var count int
		if e = db.QueryRow(ctx, "select (inventory->>'used')::int from provider_accounts where service=$1", name+":sample").Scan(&count); e != nil || count != map[string]int{"AWS": 2, "Microsoft Azure": 2, "Alibaba Cloud": 13}[name] {
			t.Fatal(name, count, e)
		}
	}
	routeCache.results = nil
	for _, r := range routes {
		routeCache.results = append(routeCache.results, domainResult{Host: r.host + ".zeetasi.cloud", Health: "Gagal"})
	}
	routeCache.until = time.Now().Add(10 * time.Minute)
	t.Cleanup(func() { routeCache.results = nil; routeCache.until = time.Time{} })
	call(buyer, "admin/environment", nil, 403)
	env := call(owner, "admin/environment", nil, 200)
	for _, expected := range []string{"Supabase Auth", "READY", "DigitalOcean:a", "Fintar", "SMTP2GO"} {
		if !strings.Contains(env, expected) {
			t.Fatal("missing service", expected)
		}
	}
	for _, secret := range []string{"mock-ocean", "synthetic-signing-secret", "ft_test_mock", "fixture-only", os.Getenv("MASTER_KEY_BASE64")} {
		if strings.Contains(env, secret) {
			t.Fatal("secret in environment report")
		}
	}
	accounts := call(owner, "admin/accounts", nil, 200)
	for _, expected := range []string{`"cpu":5`, `"used":11`, `"used":9`, `"credits":20.5`} {
		if !strings.Contains(accounts, expected) {
			t.Fatal("inventory missing", expected)
		}
	}
	if strings.Contains(accounts, "redact@") || strings.Contains(accounts, "fixture-only") {
		t.Fatal("inventory disclosure")
	}
	var version int
	if e = db.QueryRow(ctx, "select version from products where id=$1", product).Scan(&version); e != nil {
		t.Fatal(e)
	}
	change := M{"id": product, "version": version, "price": 50000}
	call(owner, "admin/prices", M{"changes": []M{change, {"id": 900000, "price": 2000, "version": 1}}}, 422)
	call(owner, "admin/prices", M{"changes": []M{change}}, 200)
	call(owner, "admin/prices", M{"changes": []M{change}}, 422)
	if !strings.Contains(call(owner, "admin/history", nil, 200), `"previous":27000`) {
		t.Fatal("price history")
	}
	rule := M{"product": product, "kind": "customer", "customer": buyer, "amount": 30000, "starts": time.Now().Add(-time.Hour), "ends": time.Now().Add(time.Hour)}
	call(owner, "admin/rules", rule, 200)
	offer := func(actor, path string) int {
		var items []struct {
			ID    int
			Price int
		}
		if e = json.Unmarshal([]byte(call(actor, path, nil, 200)), &items); e != nil {
			t.Fatal(e)
		}
		for _, p := range items {
			if p.ID == product {
				return p.Price
			}
		}
		t.Fatal("missing offer")
		return 0
	}
	if offer(buyer, "offers") != 30000 || offer(owner, "offers") != 50000 || offer("", "products") != 50000 {
		t.Fatal("offer audience")
	}
	call(owner, "admin/rules", M{"id": 1}, 200)
	if offer(buyer, "offers") != 40000 {
		t.Fatal("reseller discount")
	}
	rule["customer"] = ""
	rule["kind"] = "promo"
	rule["amount"] = 25000
	call(owner, "admin/rules", rule, 200)
	if offer("", "products") != 25000 {
		t.Fatal("scheduled promo")
	}
	if e = db.QueryRow(ctx, "select amount=21600 from orders where id=$1", id).Scan(&ok); e != nil || !ok {
		t.Fatal("price change altered order", e)
	}
	if os.Getenv("ZETA_PROBE") != "" {
		if _, e = db.Exec(ctx, "update orders set category='J2ME' where id=$1", winner); e != nil {
			t.Fatal(e)
		}
		sessionFlow(t, winner)
	}
	consoleFlow(t, product, call)
	if os.Getenv("ZETA_BROWSER") == "1" {
		browserFlow(t, owner, false)
		browserFlow(t, buyer, false)
	}
	const partner = "50000000-0000-4000-8000-000000000001"
	exec(fmt.Sprintf("insert into auth.users values('%s');insert into profiles(id,level) values('%s','Silver');update products set stock=5,version=25 where title='Test'", partner, partner))
	call(owner, "admin/rates", M{"scope": "all", "rate": 10, "hold": 0, "minimum": 100}, 200)
	var ref string
	if e = db.QueryRow(ctx, "select referral from profiles where id=$1", partner).Scan(&ref); e != nil {
		t.Fatal(e)
	}
	for n := range 2 {
		oid := fmt.Sprintf("60000000-0000-4000-8000-%012d", n)
		if e = db.QueryRow(ctx, "select version from products where id=$1", product).Scan(&version); e != nil {
			t.Fatal(e)
		}
		req := M{"id": oid, "product": product, "version": version, "referral": ref, "name": "Test"}
		call(partner, "checkout", req, 422)
		call(buyer, "checkout", req, 200)
		event["id"] = "evt_" + oid
		event["data"] = M{"currency": "IDR", "amount": 25000, "external_id": oid, "payment_request_id": "payreq_" + oid, "status": "succeeded"}
		call("", "webhook", event, 200)
		call("", "webhook", event, 200)
		if !strings.Contains(call(partner, "affiliate", nil, 200), "2500") || strings.Contains(call(buyer, "affiliate", nil, 200), "2500") {
			t.Fatal("commission isolation")
		}
		call(owner, "admin/commissions", M{"order": oid, "action": "approve"}, 200)
		pay := M{"order": oid, "action": "pay"}
		call(owner, "admin/commissions", pay, 200)
		call(owner, "admin/commissions", pay, 422)
		review["order"] = oid
		call(owner, "admin/costs", review, 200)
		if e = db.QueryRow(ctx, "select net=amount-cost-1100-2500 from profit_report where id=$1", oid).Scan(&ok); e != nil || !ok {
			t.Fatal("commission expense", e)
		}
		if n == 0 {
			exec(fmt.Sprintf("update wallets set balance=1000 where owner_id='%s'", partner))
			call(owner, "admin/refund", M{"order": oid}, 200)
			if e = db.QueryRow(ctx, "select net is null from profit_report where id=$1", oid).Scan(&ok); e != nil || !ok {
				t.Fatal("refund invalidates costs", e)
			}
			after := M{"order": oid, "status": "refunded", "version": 1, "gateway": 500, "operations": 100, "extra": 200, "tax": 300, "recovered": 1000}
			call(owner, "admin/costs", after, 200)
			if e = db.QueryRow(ctx, "select net=-cost-100 and commission=0 from profit_report where id=$1", oid).Scan(&ok); e != nil || !ok {
				t.Fatal("net refund", e)
			}

		}
	}
	if e = db.QueryRow(ctx, "select balance=1000 and (select sum(amount) from commission_debts)=0 from wallets where owner_id=$1", partner).Scan(&ok); e != nil || !ok {
		t.Fatal("pending reversal", e)
	}

	var rate int64
	if e = db.QueryRow(ctx, "select quote(p,$1) from products p where id=$2", buyer, product).Scan(&rate); e != nil {
		t.Fatal(e)
	}
	auto := M{"order": id, "price": rate, "days": 30, "enabled": true}
	call(owner, "automatic", auto, 422)
	call(buyer, "automatic", auto, 200)
	exec(fmt.Sprintf("update subscriptions set expires=now()+interval '1 hour' where order_id='%s';update products set days=29 where id=%d", id, product))
	if e = renewDue(ctx); e != nil {
		t.Fatal(e)
	}
	paused := func() {
		if e = db.QueryRow(ctx, "select agreed_price is null and expires<now()+interval '2 hours' from subscriptions where order_id=$1", id).Scan(&ok); e != nil || !ok {
			t.Fatal("automatic pause", e)
		}
	}
	paused()
	exec(fmt.Sprintf("update products set days=30 where id=%d;update wallets set balance=0 where owner_id='%s'", product, buyer))
	call(buyer, "automatic", auto, 200)
	if e = renewDue(ctx); e != nil {
		t.Fatal(e)
	}
	paused()
	exec(fmt.Sprintf("update wallets set balance=%d where owner_id='%s'", rate*2, buyer))
	call(buyer, "automatic", auto, 200)
	done := make(chan error, 8)
	for range 8 {
		go func() { done <- renewDue(ctx) }()
	}
	for range 8 {
		if e = <-done; e != nil {
			t.Fatal(e)
		}
	}
	if e = db.QueryRow(ctx, `select balance=$2 and (select expires>now()+interval '30 days' from subscriptions where order_id=$3) from wallets where owner_id=$1`, buyer, rate, id).Scan(&ok); e != nil || !ok {
		t.Fatal("concurrent renewal", e)
	}
	call(buyer, "automatic", M{"order": id, "enabled": false}, 200)
	call(owner, "admin/settings", M{"service": "DigitalOcean", "account": "b", "key": "mock-oceana"}, 200)
	exec("update resource_reservations set released=now() where service='DigitalOcean:b'")
	call(owner, "admin/capacity", M{"id": "50000000-0000-4000-8000-000000000009", "plan": "small", "region": "sgp1", "image": "linux"}, 422)
	call(owner, "admin/settings", M{"service": "DigitalOcean", "account": "b", "key": "mock-oceanb"}, 200)

}

func checkCapacity(t *testing.T) {
	ctx := t.Context()
	results := make(chan error, 12)
	for n := range 12 {
		go func() {
			tx, e := db.Begin(ctx)
			if e == nil {
				defer tx.Rollback(ctx)
				_, e = reserve(ctx, tx, user{ID: owner}, hold{ID: fmt.Sprintf("51000000-0000-4000-8000-%012d", n), Region: "sgp1", Plan: "small", Image: "linux"})
				if e == nil {
					e = tx.Commit(ctx)
				}
			}
			results <- e
		}()
	}
	total := 0
	for range 12 {
		e := <-results
		if e == nil {
			total++
		} else if e != invalid {
			t.Fatal(e)
		}
	}
	if total != 1 {
		t.Fatal("one remaining slot", total)
	}
}
