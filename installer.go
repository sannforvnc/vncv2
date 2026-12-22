package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"regexp"
	"time"

	"github.com/coder/websocket"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/term"
)

func installerCommand(action string) error {
	if os.Geteuid() != 0 {
		return errors.New("Jalankan installer dengan sudo.")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	switch action {
	case "init-terminal":
		return terminalSetup("/opt/zetacloud", hidden, verifySetup)
	case "check-wss":
		return probeSocket(ctx, "console.zeetasi.cloud", nil)
	case "check-db", "init-integrations", "check-integrations":
	default:
		return invalid
	}
	cfg, e := pgxpool.ParseConfig("")
	if e != nil || applyDatabasePassword(cfg) != nil {
		return errors.New("Konfigurasi PostgreSQL atau CA tidak valid.")
	}
	if action == "check-db" {
		conn, e := diagnose(ctx, cfg.ConnConfig)
		if e != nil {
			return e
		}
		return conn.Close(ctx)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = "zeta,public"
	db, e = pgxpool.NewWithConfig(ctx, cfg)
	if e != nil {
		return invalid
	}
	defer db.Close()
	if action == "check-integrations" {
		return integrationReport(ctx)
	}
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		return errors.New("Terminal interaktif diperlukan.")
	}
	u, err := installerOwner(ctx, db, os.Getenv("ZETA_FIRST_OWNER"))
	if err != nil {
		return err
	}
	return promptServices(u, hidden)
}

func installerOwner(ctx context.Context, pool *pgxpool.Pool, id string) (u user, err error) {
	err = pool.QueryRow(ctx, `select p.id, p.role, coalesce(a.email, '')
 from zeta.profiles p join auth.users a on a.id = p.id
 where p.id = $1 and p.role = 'superadmin' and a.email_confirmed_at is not null`, id).Scan(&u.ID, &u.Role, &u.Email)
	if errors.Is(err, pgx.ErrNoRows) {
		return user{}, errors.New("Pemilik Supabase terverifikasi tidak ditemukan.")
	}
	if err != nil {
		return user{}, fmt.Errorf("Gagal membaca akun pemilik: %w", databaseFailure(err))
	}
	return u, nil
}

func probeSocket(ctx context.Context, host string, httpClient *http.Client) error {
	ws, _, err := websocket.Dial(ctx, "wss://"+host+"/api/console", &websocket.DialOptions{HTTPClient: httpClient, HTTPHeader: http.Header{"Origin": {"https://" + host}}})
	if err != nil {
		return errors.New("Handshake WSS gagal. Periksa route console dan Caddy.")
	}
	return ws.CloseNow()
}

func promptServices(u user, ask prompt) error {
	fmt.Println("Integrasi opsional · Enter untuk lewati. Semua input disembunyikan.")
	for _, name := range []string{"Fintar", "SMTP2GO", "Cloudflare", "Provider VPS"} {
		if name == "SMTP2GO" && u.Email == "" {
			fmt.Println("SMTP2GO dilewati karena akun pemilik tidak memiliki alamat email. Atur nanti di Admin → Integrasi.")
			continue
		}
		c := config{Service: name}
		var err error
		if name == "Provider VPS" {
			c.Service, err = ask("Provider (Civo, DigitalOcean, Linode, Vultr, UpCloud, AWS, Alibaba Cloud, Microsoft Azure)")
			if err != nil {
				return err
			}
			if c.Service == "" {
				continue
			}
			if adapters[c.Service] == nil {
				fmt.Println("Provider tidak dikenal. Tambahkan di Admin → Integrasi.")
				continue
			}
			c.Account = "VPS"
		}
		label := c.Service + " API key/token"
		switch c.Service {
		case "Fintar":
			label += " sandbox (ft_test_)"
		case "Microsoft Azure":
			label = "Azure Client ID"
		case "AWS", "Alibaba Cloud":
			label = c.Service + " Access Key ID"
		}
		c.Key, err = ask(label)
		if err != nil {
			return err
		}
		if c.Key == "" {
			continue
		}
		switch c.Service {
		case "Fintar":
			c.Secret, err = ask("Webhook Secret")
		case "SMTP2GO":
			c.Sender, err = ask("Email pengirim terverifikasi (uji kirim ke pemilik)")
		case "AWS", "Alibaba Cloud":
			c.Secret, err = ask("Access Key Secret")
			if err == nil {
				c.Region, err = ask("Region")
			}
		case "Microsoft Azure":
			c.Secret, err = ask("Client Secret")
			if err == nil {
				c.Tenant, err = ask("Tenant ID")
			}
			if err == nil {
				c.Subscription, err = ask("Subscription ID")
			}
		case "Civo":
			c.Region, err = ask("Region firewall VPS Civo (Enter jika tidak tersedia)")
		}
		if err != nil {
			return err
		}
		ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
		if c.Service == "Civo" && c.Region != "" {
			civoFirewall(ctx, c)
		}
		if c.Service == "SMTP2GO" {
			_, err = db.Exec(ctx, "update profiles set contact=$2 where id=$1 and role='superadmin'", u.ID, u.Email)
		}
		if err == nil {
			err = configureService(ctx, u, c)
		}
		cancel()
		if err != nil {
			fmt.Println(c.Service, "gagal divalidasi/disimpan. Periksa izin dan format di Admin → Integrasi.")
			continue
		}
		if c.Service == "SMTP2GO" {
			fmt.Println("Email uji dalam antrean.")
			continue
		}
		fmt.Println(c.Service, "API terverifikasi.")
	}
	return nil
}

func integrationReport(ctx context.Context) error {
	state := "BELUM DIATUR"
	if os.Getenv("J2ME_STORAGE_SEALED") != "" {
		var bucket struct {
			ID     string
			Public *bool
		}
		b, e := storage(ctx, "/bucket/j2me", nil)
		state = "PERIKSA BUCKET PRIVAT j2me"
		if e == nil && json.Unmarshal(b, &bucket) == nil && bucket.ID == "j2me" && bucket.Public != nil && !*bucket.Public {
			state = "OK (metadata bucket privat)"
		}
	}
	fmt.Println("Storage:", state)
	for _, name := range []string{"SMTP2GO", "Fintar", "Cloudflare"} {
		var paused, exists bool
		err := db.QueryRow(ctx, "select paused,exists(select from settings where service=$1) from integration_controls where service=$1", name).Scan(&paused, &exists)
		if err != nil {
			return errors.New("Status integrasi tidak terbaca.")
		}
		state = "BELUM DIATUR"
		if paused {
			state = "DIJEDA"
		} else if exists {
			state = "TERKONFIGURASI"
			if name == "Fintar" {
				state = "TERKONFIGURASI (sandbox)"
			}
		}
		if name == "SMTP2GO" {
			var job string
			err = db.QueryRow(ctx, "select state from email_queue where testing order by id desc limit 1").Scan(&job)
			if err == nil {
				state += " · uji terakhir: " + job
			} else if err != pgx.ErrNoRows {
				return invalid
			}
			name = "Email (SMTP2GO)"
		} else if name == "Fintar" {
			name = "Payment (Fintar)"
		}
		fmt.Println(name+":", state)
	}
	return nil
}

func civoFirewall(ctx context.Context, c config) {
	var list struct {
		Items []struct {
			IP       string `json:"public_ip"`
			Firewall string `json:"firewall_id"`
		}
	}
	if regexp.MustCompile(`^[a-zA-Z0-9-]{1,32}$`).MatchString(c.Region) && request(ctx, "https://api.civo.com/v2/instances?per_page=100&page=1&region="+c.Region, c.Key, "", nil, &list) == nil {
		for _, vm := range list.Items {
			if vm.IP != "49.128.188.216" || !guid.MatchString(vm.Firewall) {
				continue
			}
			var rules []struct {
				Direction, Protocol, Action, Ports string
				Start                              string `json:"start_port"`
				End                                string `json:"end_port"`
				CIDR                               []string
			}
			if request(ctx, "https://api.civo.com/v2/firewalls/"+vm.Firewall+"/rules?region="+c.Region, c.Key, "", nil, &rules) != nil {
				break
			}
			fmt.Println("Civo firewall VPS · aturan aktual (tidak diubah):")
			for _, r := range rules {
				fmt.Printf("%q %q %q %q %q-%q %q\n", r.Direction, r.Protocol, r.Action, r.Ports, r.Start, r.End, r.CIDR)
			}
			return
		}
	}
	fmt.Println("Civo firewall belum terverifikasi. Periksa region, IP dan izin baca.")
}
