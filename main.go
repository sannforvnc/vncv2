package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/time/rate"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"
)

type M = map[string]any
type user struct {
	ID, Email, Role string
	Factors         []struct {
		ID, Status string
		Type       string `json:"factor_type"`
	}
	challenge      string
	EmailConfirmed string `json:"email_confirmed_at"`
}

func (u user) admin() bool { return u.Role == "superadmin" || u.Role == "administrator" }

var db *pgxpool.Pool
var authURL = os.Getenv("SUPABASE_URL")
var anon = os.Getenv("SUPABASE_PUBLISHABLE_KEY")
var client = &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

func authenticate(r *http.Request) (u user, ok bool) {
	token := r.Header.Get("Authorization")
	if !strings.HasPrefix(token, "Bearer ") || anon == "" {
		return
	}
	req, e := http.NewRequestWithContext(r.Context(), "GET", authURL+"/auth/v1/user", nil)
	if e != nil {
		return
	}
	req.Header.Set("Authorization", token)
	req.Header.Set("apikey", anon)
	res, e := client.Do(req)
	if e != nil {
		return
	}
	defer res.Body.Close()
	if res.StatusCode != 200 || json.NewDecoder(res.Body).Decode(&u) != nil || u.ID == "" || u.EmailConfirmed == "" {
		return
	}
	// Read assurance only after Supabase has verified this exact bearer.
	for _, f := range u.Factors {
		if f.Status != "verified" {
			continue
		}
		var claims struct{ AAL, Sub string }
		parts := strings.Split(strings.TrimPrefix(token, "Bearer "), ".")
		if len(parts) == 3 {
			payload, err := base64.RawURLEncoding.DecodeString(parts[1])
			if err == nil && json.Unmarshal(payload, &claims) == nil && claims.Sub == u.ID && claims.AAL == "aal2" {
				break
			}
		}
		if f.Type == "totp" {
			u.challenge = f.ID
			return
		}
		u.challenge = "unsupported"
	}
	if u.challenge != "" {
		return
	}
	_, e = db.Exec(r.Context(), "insert into profiles(id,contact) values($1,$2) on conflict(id) do update set contact=excluded.contact where profiles.contact is distinct from excluded.contact", u.ID, u.Email)
	if e == nil {
		e = db.QueryRow(r.Context(), "select role from profiles where id=$1", u.ID).Scan(&u.Role)
	}
	return u, e == nil
}
func rows(ctx context.Context, q string, args ...any) (any, error) {
	rs, e := db.Query(ctx, q, args...)
	if e != nil {
		return nil, e
	}
	return pgx.CollectRows(rs, func(r pgx.CollectableRow) (M, error) {
		row, e := pgx.RowToMap(r)
		for k, v := range row {
			if id, ok := v.([16]byte); ok {
				row[k] = pgtype.UUID{Bytes: id, Valid: true}.String()
			}
		}
		return row, e
	})
}

var invalid = errors.New("invalid")

func read(r *http.Request, v any) error {
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if d.Decode(v) != nil {
		return invalid
	}
	return nil
}
func reply(w http.ResponseWriter, v any, e error) {
	if e != nil {
		if errors.Is(e, invalid) {
			http.Error(w, "Data tidak valid atau layanan belum tersedia", 422)
		} else {
			slog.Error("operation failed", "type", http.StatusText(500))
			http.Error(w, "Operasi gagal. Periksa data dan coba lagi.", 500)
		}
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}
func api(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	path := r.URL.Path
	w.Header().Set("Cache-Control", "no-store")
	if path == "/api/console" && r.Method == "GET" {
		console(w, r)
		return
	}
	if path == "/api/display" && r.Method == "GET" {
		display(w, r)
		return
	}
	if path == "/api/admin/library" && r.Method == "POST" {
		r.Body = http.MaxBytesReader(w, r.Body, 5<<20)
	} else {
		r.Body = http.MaxBytesReader(w, r.Body, 65536)
	}
	if path == "/api/health" {
		reply(w, M{"database": "ok"}, db.Ping(ctx))
		return
	}
	if path == "/api/config" {
		reply(w, M{"url": authURL, "key": anon}, nil)
		return
	}
	if path == "/api/products" {
		v, e := rows(ctx, "select id,category,title,description,cpu,ram,days,quote(p,null) as price,status,stock,version from products p where status in ('simulation','published') and (category!='J2ME' or status!='published' or $1) order by id", emulatorEnabled)
		reply(w, v, e)
		return
	}
	if path == "/api/webhook" && r.Method == "POST" {
		reply(w, nil, webhook(r))
		return
	}
	u, ok := authenticate(r)
	if !ok && u.challenge != "" && path == "/api/me" {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Zeta-Factor", u.challenge)
	}
	if !ok {
		http.Error(w, "Masuk dengan akun terverifikasi", 401)
		return
	}
	if strings.HasPrefix(path, "/api/admin/") && !u.admin() {
		http.Error(w, "Akses ditolak", 403)
		return
	}
	if path == "/api/games" && r.Method != "GET" || (path == "/api/admin/library" && u.Role != "superadmin") {
		http.Error(w, "Akses ditolak", 403)
		return
	}
	if path == "/api/play" && r.Method == "POST" {
		reply(w, nil, play(w, r, u))
		return
	}
	v, e := private(r, u)
	reply(w, v, e)
}
func private(r *http.Request, u user) (any, error) {
	ctx := r.Context()
	switch r.Method + " " + r.URL.Path {
	case "GET /api/admin/email", "POST /api/admin/email":
		return emailAdmin(r, u)
	case "GET /api/offers":
		return rows(ctx, "select id,category,title,description,cpu,ram,days,quote(p,$2) as price,status,stock,version from products p where status in ('simulation','published') and (category!='J2ME' or status!='published' or $1) order by id", emulatorEnabled, u.ID)
	case "POST /api/terminal":
		return issueTerminal(r, u)
	case "POST /api/admin/library", "GET /api/admin/library":
		return library(r, u)
	case "GET /api/games":
		var order pgtype.UUID
		if order.Scan(r.URL.Query().Get("order")) != nil {
			return nil, invalid
		}
		return rows(ctx, "select id,title,description,category,instructions,cover,version,bytes,compatibility,cardinality(endpoints)>0 online,owner_id from j2me_allowed where owner_id=$1 and order_id=$2 order by title,version", u.ID, r.URL.Query().Get("order"))
	case "GET /api/me":
		return rows(ctx, "select p.*,l.discount from profiles p left join levels l on level=name where id=$1", u.ID)
	case "POST /api/admin/delivery", "POST /api/claim":
		return delivery(r, u, r.URL.Path == "/api/admin/delivery")
	case "GET /api/orders":
		return rows(ctx, `select o.id,o.title,o.amount,o.status,o.created,o.checkout,o.live,o.kind,o.days,o.category,i.number,i.issued,s.expires,s.revoked,(select state from provisioning_jobs where order_id=o.id) fulfillment,
 case when not o.live and s.expires>now() and not s.revoked and p.status='published' and quote(p,o.owner_id)>=p.floor_price then quote(p,o.owner_id) end renewal_price,p.days renewal_days,s.agreed_price,s.agreed_days,exists(select from console_targets t where t.order_id=o.id) terminal
 from orders o left join invoices i on i.order_id=o.id left join subscriptions s on s.order_id=o.id
 left join products p on p.id=o.product
 where o.owner_id=$1 order by o.created desc`, u.ID)
	case "POST /api/apply":
		_, e := db.Exec(ctx, "update profiles set applied=true where id=$1", u.ID)
		return nil, e
	case "GET /api/admin/domains":
		return domains(ctx)
	case "GET /api/admin/monitor":
		return monitor(ctx)
	case "GET /api/admin/products":
		return rows(ctx, "select * from products order by id")
	case "GET /api/admin/customers":
		return rows(ctx, "select id,role,level,applied from profiles order by applied desc")
	case "GET /api/admin/levels":
		return rows(ctx, "select * from levels order by discount")
	case "GET /api/admin/orders":
		return rows(ctx, "select *, (select state from provisioning_jobs where order_id=orders.id) fulfillment,amount-cost-fee as gross_after_fee from orders order by created desc")
	case "GET /api/admin/logs":
		return rows(ctx, "select * from audit_logs order by id desc limit 100")
	case "GET /api/admin/environment":
		if u.Role != "superadmin" {
			return nil, invalid
		}
		return environment(ctx)
	case "GET /api/admin/settings":
		return rows(ctx, `select s.service,s.version,s.created,c.paused,s.version=max(s.version) over(partition by s.service) latest
 from settings s left join integration_controls c using(service) order by s.created desc`)
	case "POST /api/admin/integration":
		return nil, integrationControl(r, u)
	case "POST /api/admin/sync":
		var x struct{ Service string }
		if u.Role != "superadmin" || read(r, &x) != nil {
			return nil, invalid
		}
		return nil, syncAccount(ctx, x.Service)
	case "POST /api/admin/settings":
		return nil, configure(r, u)
	case "POST /api/checkout":
		return checkout(r, u)
	}
	switch r.URL.Path {
	case "/api/admin/costs":
		return costs(r, u)
	case "/api/admin/capacity":
		return capacity(r, u)
	case "/api/affiliate", "/api/admin/rates", "/api/admin/commissions":
		return affiliate(r, u)
	case "/api/admin/history", "/api/admin/prices", "/api/admin/rules":
		return prices(r, u)
	case "/api/admin/accounts", "/api/admin/tickets", "/api/admin/refund", "/api/admin/analytics", "/api/tickets", "/api/notifications", "/api/wallet", "/api/ledger", "/api/automatic", "/api/renew":
		return business(r, u)
	}
	if !u.admin() || r.Method != "POST" {
		return nil, invalid
	}
	tx, e := db.Begin(ctx)
	if e != nil {
		return nil, e
	}
	defer tx.Rollback(ctx)
	var detail any
	switch r.URL.Path {
	case "/api/admin/product":
		var p struct {
			ID, CPU, RAM, Days, Stock, Version   int
			Title, Category, Description, Status string
			Price, Cost, Floor_price             *int64
		}
		if read(r, &p) != nil || p.CPU < 0 || p.RAM < 0 || p.Price != nil && (p.Cost != nil && *p.Price < *p.Cost || p.Floor_price != nil && *p.Price < *p.Floor_price) {
			return nil, invalid
		}
		args := []any{p.Title, p.Category, p.Description, p.CPU, p.RAM, p.Days, p.Stock, p.Status, p.Price, p.Cost, p.Floor_price}
		q := "insert into products(title,category,description,cpu,ram,days,stock,status,price,cost,floor_price) values($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)"
		if p.Category == "J2ME" && p.Status == "published" && (!emulatorEnabled || docker(ctx, nil, "image", "inspect", emulatorImage) != nil) {
			return nil, invalid
		}
		if p.ID != 0 {
			q = "update products set (title,category,description,cpu,ram,days,stock,status,price,cost,floor_price,version)=($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,version+1) where id=$12 and version=$13"
			args = append(args, p.ID, p.Version)
		}
		e = tx.QueryRow(ctx, q+" returning id", args...).Scan(&p.ID)
		detail = p
	case "/api/admin/level":
		var l struct {
			ID, Level string
			Discount  int
		}
		if read(r, &l) != nil {
			return nil, invalid
		}
		if l.ID == "" {
			e = tx.QueryRow(ctx, "update levels set discount=$1 where name=$2 returning name", l.Discount, l.Level).Scan(&l.Level)
		} else {
			e = tx.QueryRow(ctx, "update profiles set level=nullif($1,'') where id=$2 and applied returning level is not null", l.Level, l.ID).Scan(new(bool))
		}
		detail = l
	case "/api/admin/coupon":
		var c struct {
			Code               string
			Percent, Remaining int
			Expires            time.Time
		}
		if read(r, &c) != nil || c.Code == "" || c.Remaining < 1 || !c.Expires.After(time.Now()) {
			return nil, invalid
		}
		_, e = tx.Exec(ctx, "insert into coupons values($1,$2,$3,$4)", c.Code, c.Percent, c.Remaining, c.Expires)
		detail = c
	default:
		return nil, invalid
	}
	if e != nil {
		return nil, e
	}
	return nil, audit(ctx, tx, u, r.URL.Path, detail)
}
func audit(ctx context.Context, tx pgx.Tx, u user, action string, detail any) error {
	_, e := tx.Exec(ctx, "insert into audit_logs(actor,action,detail) values($1,$2,$3)", u.ID, action, detail)
	if e != nil {
		return e
	}
	return tx.Commit(ctx)
}
func main() {
	if len(os.Args) == 2 && (os.Args[1] == "setup" || os.Args[1] == "setup-dashboard") {
		if err := runSetup(os.Args[1] == "setup-dashboard"); err != nil {
			slog.Error("Setup gagal atau kedaluwarsa. Periksa terminal dan jalankan kembali installer.")
			os.Exit(1)
		}
		return
	}
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stderr, nil)))
	mode := os.Getenv("ZETA_PROCESS")
	if mode != "" && mode != "api" && mode != "worker" {
		panic("invalid ZETA_PROCESS")
	}
	if os.Getenv("DATABASE_URL") == "" && (os.Getenv("PGDATABASE") == "" || os.Getenv("PGHOST") == "") {
		panic("missing DATABASE_URL or PGHOST and PGDATABASE")
	}
	if authURL != "" || anon != "" || os.Getenv("ZETA_REQUIRE_AUTH") == "1" {
		if authURL == "" || anon == "" {
			panic("missing SUPABASE_URL or SUPABASE_PUBLISHABLE_KEY")
		}
		if _, e := vault(); e != nil {
			panic("invalid MASTER_KEY_BASE64")
		}
	}
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer cancel()
	if anon != "" && (!publicKey(anon) || !strings.HasPrefix(authURL, "https://")) {
		panic("expected HTTPS and a Supabase publishable key")
	}
	cfg, e := pgxpool.ParseConfig(os.Getenv("DATABASE_URL"))
	if e != nil {
		panic("database configuration")
	}
	if e = applyDatabasePassword(cfg); e != nil {
		panic("invalid database password configuration")
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = "zeta,public"
	db, e = pgxpool.NewWithConfig(ctx, cfg)
	if e != nil || db.Ping(ctx) != nil {
		panic("database unavailable")
	}
	defer db.Close()
	if emulatorEnabled && !runtimeReady(ctx) {
		emulatorEnabled = false
		slog.Error("J2ME disabled: image or cgroup limits unavailable")
	}
	var jobs sync.WaitGroup
	if mode != "api" {
		for _, fn := range []func(context.Context){worker, mailWorker, providerWorker, renewalWorker} {
			jobs.Go(func() { fn(ctx) })
		}
		defer jobs.Wait()
	}
	if mode == "worker" {
		<-ctx.Done()
		return
	}
	router := chi.NewRouter()
	router.Use(middleware.RequestID, middleware.Recoverer)
	limit := rate.NewLimiter(80, 160)
	router.HandleFunc("/api/*", func(w http.ResponseWriter, r *http.Request) {
		if !limit.Allow() {
			http.Error(w, "Coba lagi nanti", 429)
			return
		}
		api(w, r)
	})
	router.Handle("/*", http.FileServer(http.Dir("dist")))
	s := http.Server{Addr: "127.0.0.1:8080", Handler: router, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 20 * time.Second, WriteTimeout: 35 * time.Second}
	go func() {
		if e := s.ListenAndServe(); e != nil && !errors.Is(e, http.ErrServerClosed) {
			slog.Error("listen failed")
			os.Exit(1)
		}
	}()
	<-ctx.Done()
	stop, end := context.WithTimeout(context.Background(), 10*time.Second)
	defer end()
	if s.Shutdown(stop) != nil {
		slog.Error("shutdown timeout")
	}
}
