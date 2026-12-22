package main

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"github.com/jackc/pgx/v5"
	"net/http"
	"os"
	"strings"
)

type config struct{ Service, Account, Key, Secret, Sender, Tenant, Subscription, Region string }

func vault() (cipher.AEAD, error) {
	return keyBox(os.Getenv("MASTER_KEY_BASE64"))
}
func keyBox(encoded string) (cipher.AEAD, error) {
	k, e := base64.StdEncoding.DecodeString(encoded)
	if e != nil || len(k) != 32 {
		return nil, invalid
	}
	b, e := aes.NewCipher(k)
	if e != nil {
		return nil, e
	}
	return cipher.NewGCMWithRandomNonce(b)
}
func request(ctx context.Context, endpoint, key, id string, payload, out any) error {
	var body []byte
	method := "GET"
	if payload != nil {
		var e error
		body, e = json.Marshal(payload)
		if e != nil {
			return e
		}
		method = "POST"
	}
	req, e := http.NewRequestWithContext(ctx, method, endpoint, bytes.NewReader(body))
	if e != nil {
		return e
	}
	if endpoint == "https://api.smtp2go.com/v3/email/send" {
		req.Header.Set("X-Smtp2go-Api-Key", key)
	} else {
		req.Header.Set("Authorization", "Bearer "+key)
	}
	if id != "" {
		req.Header.Set("Idempotency-Key", id)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	res, e := client.Do(req)
	if e != nil {
		return invalid
	}
	defer res.Body.Close()
	if res.StatusCode/100 != 2 {
		return invalid
	}
	return json.NewDecoder(res.Body).Decode(out)
}

const payments = "https://api.fintar.id/v1/transactions"

type provider interface {
	Inventory(context.Context, config) (M, error)
}
type ocean struct{}

func (ocean) Inventory(ctx context.Context, c config) (M, error) {
	key := c.Key
	var a struct {
		Account struct {
			Limit  *int `json:"droplet_limit"`
			UUID   string
			Team   struct{ UUID string }
			Status string
		}
	}
	var d struct{ Meta struct{ Total *int } }
	const base = "https://api.digitalocean.com/v2/"
	if request(ctx, base+"account", key, "", nil, &a) != nil || a.Account.Status != "active" || request(ctx, base+"droplets?per_page=1", key, "", nil, &d) != nil || d.Meta.Total == nil || a.Account.Limit == nil || *a.Account.Limit < 0 || *d.Meta.Total < 0 {
		return nil, invalid
	}
	info := M{"limit": a.Account.Limit, "used": *d.Meta.Total, "slots": max(0, *a.Account.Limit-*d.Meta.Total)}
	scope := a.Account.Team.UUID
	if scope == "" {
		scope = a.Account.UUID
	}
	if scope != "" {
		info["scope"] = fmt.Sprintf("%x", sha256.Sum256([]byte(scope)))
		catalog(ctx, key, info)
	}
	return info, nil
}
func checkCloudflare(ctx context.Context, key string) error {
	var response struct {
		Success bool
		Result  []struct{ Name string }
	}
	if request(ctx, "https://api.cloudflare.com/client/v4/zones?name=zeetasi.cloud", key, "", nil, &response) != nil || !response.Success {
		return invalid
	}
	for _, zone := range response.Result {
		if zone.Name == "zeetasi.cloud" {
			return nil
		}
	}
	return invalid
}

func configure(r *http.Request, u user) error {
	ctx := r.Context()
	var c config
	if u.Role != "superadmin" || read(r, &c) != nil || c.Key == "" {
		return invalid
	}
	return configureService(ctx, u, c)
}
func configureService(ctx context.Context, u user, c config) error {
	if u.Role != "superadmin" || c.Key == "" {
		return invalid
	}
	_, e := vault()
	if e != nil {
		return e
	}
	info := M{}
	switch c.Service {
	case "Cloudflare":
		if e := checkCloudflare(ctx, c.Key); e != nil {
			return e
		}
	case "SMTP2GO":
		return stageEmail(ctx, u, c)
	case "Fintar":
		if !strings.HasPrefix(c.Key, "ft_test_") || len(c.Secret) < 16 {
			return invalid
		}
		var res M
		if request(ctx, payments, c.Key, "", nil, &res) != nil || res == nil {
			return invalid
		}
	default:
		if strings.TrimSpace(c.Account) == "" || len(c.Account) > 80 {
			return invalid
		}
		p, ok := adapters[c.Service]
		if !ok {
			return invalid
		}
		info, e = p.Inventory(ctx, c)
		if e != nil {
			return e
		}
		c.Service += ":" + c.Account
	}
	tx, e := db.Begin(ctx)
	if e != nil {
		return e
	}
	defer tx.Rollback(ctx)
	if e = saveConfig(ctx, tx, c, info); e != nil {
		return e
	}
	return audit(ctx, tx, u, "API validated", info)
}
func saveConfig(ctx context.Context, tx pgx.Tx, c config, info M) error {
	box, e := vault()
	if e != nil {
		return e
	}
	raw, e := json.Marshal(c)
	if e != nil {
		return e
	}
	var version int
	e = tx.QueryRow(ctx, "select coalesce(max(version),0)+1 from settings where service=$1", c.Service).Scan(&version)
	if e != nil {
		return e
	}
	encrypted := box.Seal(nil, nil, raw, []byte(fmt.Sprint(c.Service, "/", version)))
	_, e = tx.Exec(ctx, "insert into settings(service,version,secret) values($1,$2,$3)", c.Service, version, encrypted)
	if e != nil {
		return e
	}
	if name, _, ok := strings.Cut(c.Service, ":"); ok && adapters[name] != nil {
		_, e = tx.Exec(ctx, `insert into provider_accounts(service,version,inventory) values($1,$2,$3) on conflict(service) do update set version=excluded.version,inventory=excluded.inventory,synced=now(),failure=null`, c.Service, version, info)
		if e != nil {
			return e
		}
	}
	info["service"] = c.Service
	info["version"] = version
	return nil
}
func current(ctx context.Context, service string) (c config, e error) {
	b, e := vault()
	if e != nil {
		return
	}
	var raw []byte
	var version int
	e = db.QueryRow(ctx, "select version,secret from settings where service=$1 order by version desc limit 1", service).Scan(&version, &raw)
	if e != nil {
		return c, invalid
	}
	data, e := b.Open(nil, nil, raw, []byte(fmt.Sprint(service, "/", version)))
	if e != nil {
		return
	}
	e = json.Unmarshal(data, &c)
	return
}

// Version fencing prevents an old sync from overwriting a new credential's inventory.
func syncAccount(ctx context.Context, service string) error {
	var version int
	if e := db.QueryRow(ctx, "select version from provider_accounts where enabled and service=$1", service).Scan(&version); e != nil {
		return invalid
	}
	c, e := current(ctx, service)
	var info M
	if e == nil {
		name, _, _ := strings.Cut(service, ":")
		p := adapters[name]
		if p == nil {
			return invalid
		}
		info, e = p.Inventory(ctx, c)
	}
	if e != nil {
		if _, err := db.Exec(ctx, "update provider_accounts set failure='Sinkronisasi gagal' where service=$1 and version=$2", service, version); err != nil {
			return err
		}
		return invalid
	}
	tag, e := db.Exec(ctx, "update provider_accounts set inventory=$1,synced=now(),failure=null where enabled and service=$2 and version=$3", info, service, version)
	if e != nil {
		return e
	}
	if tag.RowsAffected() != 1 {
		return invalid
	}
	return nil
}

// Pause new work only: previously issued invoices must still reconcile.
func integrationControl(r *http.Request, u user) error {
	ctx := r.Context()
	var x struct {
		Service, Action string
		Version         int
	}
	if u.Role != "superadmin" || read(r, &x) != nil || x.Version < 1 || (x.Service != "Fintar" && x.Service != "SMTP2GO" && x.Service != "Cloudflare") {
		return invalid
	}
	if x.Action == "test" {
		c, e := current(ctx, x.Service)
		if e != nil {
			return e
		}
		if x.Service == "SMTP2GO" {
			return stageEmail(ctx, u, c)
		}
		var result M
		var testErr error
		if x.Service == "Cloudflare" {
			testErr = checkCloudflare(ctx, c.Key)
		} else if request(ctx, payments, c.Key, "", nil, &result) != nil || result == nil {
			testErr = invalid
		}
		if testErr != nil {
			if _, err := db.Exec(ctx, "insert into audit_logs(actor,action,detail) values($1,'integration.failed',$2)", u.ID, x); err != nil {
				return err
			}
			return invalid
		}
	} else if x.Action != "pause" && x.Action != "resume" {
		return invalid
	}
	tx, e := db.Begin(ctx)
	if e != nil {
		return e
	}
	defer tx.Rollback(ctx)
	tag, e := tx.Exec(ctx, `update integration_controls set paused=case when $3='test' then paused else $3='pause' end,changed=now()
 where service=$1 and $2=(select max(version) from settings where service=$1)`, x.Service, x.Version, x.Action)
	if e != nil {
		return e
	}
	if tag.RowsAffected() != 1 {
		return invalid
	}
	return audit(ctx, tx, u, "integration."+x.Action, x)
}
