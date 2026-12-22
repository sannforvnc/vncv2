package main

import (
	"context"
	"os"
	"strings"
	"time"
)

type environmentCheck struct {
	Service, Status, Guide string
	Checked                *time.Time
}

func environment(ctx context.Context) ([]environmentCheck, error) {
	now := time.Now().UTC()
	checks := []environmentCheck{}
	add := func(name string, configured, ok bool, guide string, checked *time.Time) {
		state := "NEEDS_CONFIGURATION"
		if configured {
			state = "CONNECTION_FAILED"
			if ok {
				state = "READY"
			}
		}
		checks = append(checks, environmentCheck{name, state, guide, checked})
	}
	add("PostgreSQL", true, db.Ping(ctx) == nil, "Koneksi database aplikasi.", &now)
	_, e := vault()
	add("Master key", e == nil, e == nil, "Dikelola oleh server. Simpan cadangan terenkripsi.", &now)
	auth := authURL != "" && anon != ""
	add("Supabase Auth", auth, auth && supabaseCheck(ctx, authURL, anon, false), "Project Settings → API Keys. Gunakan publishable atau anon.", &now)
	key := os.Getenv("J2ME_STORAGE_KEY")
	sealed := os.Getenv("J2ME_STORAGE_SEALED")
	if sealed != "" {
		key, e = storageKey(sealed)
		if e != nil {
			key = ""
		}
	}
	add("Supabase · kunci server", sealed != "" || key != "", key != "" && supabaseCheck(ctx, authURL, key, true), "Opsional untuk Storage J2ME. Uji hak admin Auth, bukan isi bucket.", &now)
	domainsList, e := domains(ctx)
	if e != nil {
		return nil, e
	}
	for _, d := range domainsList {
		add(d.Host, true, d.Health == "DB OK", "DNS: "+d.DNS+" · HTTPS: "+d.HTTPS+" · "+d.Health, &d.Checked)
	}
	// The operational checks are observations from actual tests, not a new
	// payment, mail delivery or provider sync triggered by viewing the page.
	rows, e := db.Query(ctx, `select c.service,c.paused,max(s.created),
 (select max(created) from audit_logs where action='integration.test' and detail->>'Service'=c.service),
 (select max(created) from audit_logs where action='integration.failed' and detail->>'Service'=c.service)
 from integration_controls c left join settings s using(service) group by c.service,c.paused order by c.service`)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	for rows.Next() {
		var service string
		var paused bool
		var saved, tested, failed *time.Time
		if e = rows.Scan(&service, &paused, &saved, &tested, &failed); e != nil {
			return nil, e
		}
		guide := "Dashboard Fintar → API key test & webhook secret. Hanya sandbox."
		if tested == nil || saved != nil && saved.After(*tested) {
			tested = saved
		}
		ok := saved != nil
		if failed != nil && (tested == nil || failed.After(*tested)) {
			tested = failed
			ok = false
			guide += " Uji gagal, periksa izin API."
		}
		if service == "Cloudflare" {
			guide = "Token Zone Read untuk zeetasi.cloud. Pemeriksaan ini tidak mengubah DNS."
			if !ok && tested != nil {
				guide += " Uji gagal, periksa izin token."
			}
		}
		if service == "SMTP2GO" {
			guide = "SMTP2GO → Sending → API Keys. Verifikasi pengirim di Verified Senders."
		}
		if paused {
			guide = "Dijeda. " + guide
		}
		add(service, !paused && saved != nil, ok, guide, tested)
	}
	if e = rows.Err(); e != nil {
		return nil, e
	}
	var state string
	var attempted *time.Time
	e = db.QueryRow(ctx, `select coalesce((select state from email_queue where testing order by id desc limit 1),''),(select max(created) from email_logs where job=(select id from email_queue where testing order by id desc limit 1))`).Scan(&state, &attempted)
	if e != nil {
		return nil, e
	}
	if state != "" && state != "accepted" {
		add("SMTP2GO · uji terbaru", state == "dead" || state == "uncertain", false, "Antrean email: "+state+". Periksa sebelum mencoba lagi.", attempted)
	}
	accounts, e := db.Query(ctx, "select service,enabled,failure is null,synced from provider_accounts order by service")
	if e != nil {
		return nil, e
	}
	defer accounts.Close()
	seen := map[string]bool{}
	for accounts.Next() {
		var name string
		var enabled, ok bool
		var at time.Time
		if e = accounts.Scan(&name, &enabled, &ok, &at); e != nil {
			return nil, e
		}
		provider, _, _ := strings.Cut(name, ":")
		seen[provider] = true
		guide := "Sinkronisasi berhasil terakhir. Kelola di Provider."
		if !enabled {
			guide = "Nonaktif. Buka Provider untuk mengaktifkan."
		} else if !ok {
			guide = "Sinkronisasi gagal. Periksa akses baca dan uji ulang di Provider. Waktu sukses terakhir:"
		}
		add(name, enabled, ok, guide, &at)
	}
	if e = accounts.Err(); e != nil {
		return nil, e
	}
	for name := range adapters {
		if !seen[name] {
			add(name, false, false, "Opsional · Buat kredensial baca inventaris di panel API provider.", nil)
		}
	}
	return checks, nil
}
