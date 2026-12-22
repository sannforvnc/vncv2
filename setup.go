package main

import (
	"context"
	"crypto/rand"

	"encoding/base64"

	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"

	"os"
	"path/filepath"
	"regexp"
	"strings"

	"time"

	"crypto/tls"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/term"
)

type setupInput struct {
	Project, Public, Storage, Host, Password, Owner, Mode string
}

var projectPattern = regexp.MustCompile(`^https://([a-z0-9]{8,40})\.supabase\.co$`)
var poolerPattern = regexp.MustCompile(`^[a-z0-9-]+\.pooler\.supabase\.com$`)
var ownerPattern = regexp.MustCompile(`^[a-f0-9]{8}(-[a-f0-9]{4}){3}-[a-f0-9]{12}$`)
var envValue = regexp.MustCompile(`^[a-zA-Z0-9_./:@%+=,~-]+$`)

// applyDatabasePassword decodes the installer format while retaining support
// for the standard pgx environment and connection strings on older installs.
func applyDatabasePassword(cfg *pgxpool.Config) error {
	encoded := os.Getenv("PGPASSWORD_BASE64")
	if encoded == "" {
		return nil
	}
	if os.Getenv("PGPASSWORD") != "" || os.Getenv("DATABASE_URL") != "" || len(encoded) > 5464 {
		return invalid
	}
	password, err := base64.StdEncoding.Strict().DecodeString(encoded)
	if err != nil || len(password) == 0 || len(password) > 4096 || strings.ContainsAny(string(password), "\x00\r\n") {
		return invalid
	}
	cfg.ConnConfig.Password = string(password)
	return nil
}

// Classify legacy keys before allowing them into public configuration.
// Supabase itself validates the API key. Never authorize a user from these claims.
func keyRole(key string) string {
	parts := strings.Split(key, ".")
	if len(parts) != 3 {
		return ""
	}
	raw, e := base64.RawURLEncoding.DecodeString(parts[1])
	var payload struct{ Role string }
	if e != nil || json.Unmarshal(raw, &payload) != nil {
		return ""
	}
	return payload.Role
}
func publicKey(key string) bool {
	return envValue.MatchString(key) && (strings.HasPrefix(key, "sb_publishable_") || keyRole(key) == "anon")
}
func storageKey(sealed string) (string, error) {
	box, e := vault()
	if e != nil {
		return "", invalid
	}
	raw, e := base64.StdEncoding.DecodeString(sealed)
	if e != nil {
		return "", invalid
	}
	b, e := box.Open(nil, nil, raw, []byte(authURL))
	return string(b), e
}
func supabaseCheck(ctx context.Context, project, key string, private bool) bool {
	path := "/auth/v1/settings"
	if private {
		path = "/auth/v1/admin/users?page=1&per_page=1"
	}
	req, e := http.NewRequestWithContext(ctx, "GET", project+path, nil)
	if e != nil {
		return false
	}
	req.Header.Set("apikey", key)
	if private && !strings.HasPrefix(key, "sb_secret_") {
		req.Header.Set("Authorization", "Bearer "+key)
	}
	res, e := client.Do(req)
	if e != nil {
		return false
	}
	defer res.Body.Close()
	var data struct {
		External map[string]bool
		Users    []json.RawMessage
	}
	if res.StatusCode != 200 || json.NewDecoder(io.LimitReader(res.Body, 1<<18)).Decode(&data) != nil {
		return false
	}
	if private {
		return data.Users != nil
	}
	return data.External != nil
}
func (s setupInput) keys() error {
	if !projectPattern.MatchString(s.Project) || !publicKey(s.Public) {
		return errors.New("Periksa URL proyek dan kunci publik Supabase.")
	}
	if s.Storage != "" && (!envValue.MatchString(s.Storage) || (!strings.HasPrefix(s.Storage, "sb_secret_") && keyRole(s.Storage) != "service_role")) {
		return errors.New("Gunakan Secret Key Supabase untuk penyimpanan.")
	}
	return nil
}
func (s setupInput) database() (string, error) {
	if e := s.keys(); e != nil {
		return "", e
	}
	m := projectPattern.FindStringSubmatch(s.Project)
	if !ownerPattern.MatchString(s.Owner) || (s.Mode != "staging" && s.Mode != "public") {
		return "", errors.New("Periksa UUID pemilik dan mode instalasi.")
	}
	if len(s.Password) == 0 || len(s.Password) > 4096 || strings.ContainsAny(s.Password, "\x00\r\n") {
		return "", errors.New("Masukkan password database tanpa baris baru.")
	}
	if s.Host == "db."+m[1]+".supabase.co" {
		return "postgres", nil
	}
	if poolerPattern.MatchString(s.Host) {
		return "postgres." + m[1], nil
	}
	return "", errors.New("Salin host Direct atau Session pooler port 5432 dari Connect di Supabase.")
}

const caFile = "/opt/zetacloud/supabase-root-2021.crt"

func verifyKeys(ctx context.Context, s setupInput) error {
	if !supabaseCheck(ctx, s.Project, s.Public, false) {
		return errors.New("Supabase Auth gagal. Periksa URL dan kunci publik.")
	}
	if s.Storage != "" && !supabaseCheck(ctx, s.Project, s.Storage, true) {
		return errors.New("Kunci server Supabase tidak dapat diverifikasi.")
	}
	return nil
}

const projectURL = "https://vdyhtavaolqzseitflpz.supabase.co"
const poolHost = "aws-0-ap-northeast-2.pooler.supabase.com"

func databaseFailure(err error) error {
	var pg *pgconn.PgError
	var cert *tls.CertificateVerificationError
	var dns *net.DNSError
	switch {
	case errors.As(err, &pg):
		switch {
		case strings.Contains(strings.ToLower(pg.Message), "tenant"):
			return errors.New("Pooler: proyek atau pengguna tidak ditemukan. Cocokkan region dan postgres.<project-ref> di Connect.")
		case pg.Code == "28P01":
			return errors.New("Autentikasi ditolak (28P01). Masukkan Database Password asli, tanpa URL encoding. Periksa pengguna pooler.")
		case pg.Code == "3D000":
			return errors.New("Database tidak ditemukan (3D000). Periksa nama database.")
		case pg.Code == "28000":
			return errors.New("Akses ditolak (28000). Periksa role dan Network Restrictions Supabase untuk IP VPS.")
		case pg.Code == "53300":
			return errors.New("Batas koneksi pooler tercapai (53300). Periksa sesi aktif.")
		}
		if regexp.MustCompile("^[A-Z0-9]{5}$").MatchString(pg.Code) {
			return fmt.Errorf("PostgreSQL menolak operasi (SQLSTATE %s). Periksa log proyek Supabase.", pg.Code)
		}
	case errors.As(err, &cert):
		return errors.New("Sertifikat TLS ditolak. Periksa CA Supabase, nama host dan waktu VPS.")
	case errors.As(err, &dns):
		return errors.New("DNS gagal. Periksa resolver dan nama host.")
	case errors.Is(err, context.DeadlineExceeded):
		return errors.New("Waktu koneksi habis. Periksa firewall keluar, Network Restrictions dan status pooler.")
	}
	return errors.New("Sesi PostgreSQL terputus. Periksa mode Session, batas koneksi dan log pooler.")
}

func diagnose(ctx context.Context, c *pgx.ConnConfig) (*pgx.Conn, error) {
	if !strings.HasPrefix(c.Host, "/") {
		if poolerPattern.MatchString(c.Host) {
			if c.Port != 5432 || c.Database != "postgres" || !strings.HasPrefix(c.User, "postgres.") {
				return nil, errors.New("Shared Session Pooler memerlukan port 5432, database postgres dan postgres.<project-ref>.")
			}
			fmt.Println("Shared Session Pooler · 5432 · database postgres")
		}
		if _, err := net.DefaultResolver.LookupHost(ctx, c.Host); err != nil {
			return nil, errors.New("DNS PostgreSQL gagal. Periksa host dan resolver VPS.")
		}
		fmt.Println("DNS PostgreSQL: OK")
		d := net.Dialer{Timeout: 6 * time.Second}
		tcp, err := d.DialContext(ctx, "tcp", net.JoinHostPort(c.Host, fmt.Sprint(c.Port)))
		if err != nil {
			return nil, fmt.Errorf("TCP %d gagal. Periksa UFW dan Civo keluar, Network Restrictions Supabase dan IP VPS.", c.Port)
		}
		tcp.Close()
		fmt.Println("TCP PostgreSQL: OK")
		if c.Host != "127.0.0.1" {
			if c.TLSConfig == nil || c.TLSConfig.InsecureSkipVerify {
				return nil, errors.New("TLS verify-full wajib.")
			}
			c.Fallbacks = nil
			c.TLSConfig.VerifyConnection = func(tls.ConnectionState) error { fmt.Println("TLS PostgreSQL: sertifikat dan host valid"); return nil }
		}
	}
	conn, err := pgx.ConnectConfig(ctx, c)
	if err != nil {
		return nil, databaseFailure(err)
	}
	var database, role string
	if err = conn.QueryRow(ctx, "select current_database(), current_user").Scan(&database, &role); err != nil {
		conn.Close(ctx)
		return nil, databaseFailure(err)
	}
	want := c.User
	if poolerPattern.MatchString(c.Host) {
		want = "postgres"
	}
	if database != c.Database || role != want {
		conn.Close(ctx)
		return nil, errors.New("Database atau role aktif tidak cocok dengan konfigurasi.")
	}
	fmt.Println("Autentikasi, database dan query PostgreSQL: OK")
	return conn, nil
}

func verifySetup(ctx context.Context, s setupInput, user string) error {
	if err := verifyKeys(ctx, s); err != nil {
		return err
	}
	c, err := pgx.ParseConfig("host=" + s.Host + " port=5432 dbname=postgres user=" + user + " sslmode=verify-full sslrootcert=" + caFile)
	if err != nil {
		return errors.New("Periksa konfigurasi TLS dan file CA Supabase.")
	}
	c.Password = s.Password
	conn, err := diagnose(ctx, c)
	if err != nil {
		return err
	}
	defer conn.Close(ctx)
	var fresh, confirmed bool
	e := conn.QueryRow(ctx, "select to_regnamespace('zeta') is null, exists(select from auth.users where id=$1 and email_confirmed_at is not null)", s.Owner).Scan(&fresh, &confirmed)
	if e != nil {
		return databaseFailure(e)
	}
	if !confirmed {
		return errors.New("Pastikan UUID pemilik terdaftar dan email telah dikonfirmasi di Supabase Auth.")
	}
	if !fresh {
		return errors.New("Skema ZetaCloud sudah ada. Pulihkan konfigurasi dan master key asli.")
	}
	return nil
}

func saveSetup(dir string, s setupInput, user string) error {
	key := make([]byte, 32)
	rand.Read(key)
	master := base64.StdEncoding.EncodeToString(key)
	var sealed string
	if s.Storage != "" {
		box, e := keyBox(master)
		if e != nil {
			return e
		}
		sealed = base64.StdEncoding.EncodeToString(box.Seal(nil, nil, []byte(s.Storage), []byte(s.Project)))
	}
	f, e := os.CreateTemp(dir, ".setup-")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	_, e = fmt.Fprintf(f, `PGHOST=%s
PGPORT=5432
PGDATABASE=postgres
PGUSER=%s
PGPASSWORD_BASE64=%s
PGSSLMODE=verify-full
PGSSLROOTCERT=%s
SUPABASE_URL=%s
SUPABASE_PUBLISHABLE_KEY=%s
ZETA_REQUIRE_AUTH=1
MASTER_KEY_BASE64=%s
J2ME_STORAGE_SEALED=%s
ZETA_FIRST_OWNER=%s
ZETA_FIRST_MODE=%s
`, s.Host, user, base64.StdEncoding.EncodeToString([]byte(s.Password)), caFile, s.Project, s.Public, master, sealed, s.Owner, s.Mode)
	if e == nil {
		e = f.Sync()
	}
	closeErr := f.Close()
	if e != nil || closeErr != nil {
		return invalid
	}
	return os.Link(f.Name(), filepath.Join(dir, ".env"))
}

type prompt func(string) (string, error)

func hidden(label string) (string, error) {
	fmt.Fprint(os.Stderr, label, ": ")
	b, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Fprintln(os.Stderr)
	if err != nil || len(b) > 4096 {
		return "", errors.New("Input gagal. Gunakan terminal interaktif VPS.")
	}
	return string(b), nil
}

func terminalSetup(dir string, ask prompt, verify func(context.Context, setupInput, string) error) error {
	s := setupInput{Project: projectURL, Host: poolHost, Mode: "public"}
	fmt.Println("Supabase:", s.Project, "·", s.Host, "· pastikan ini proyek Anda")
	var err error
	for _, field := range []struct {
		label string
		value *string
	}{
		{"Publishable Key", &s.Public}, {"Secret Key (Enter untuk lewati)", &s.Storage},
		{"Database Password asli (bukan GitHub/API key, tanpa URL encoding)", &s.Password},
		{"User UID pemilik terverifikasi (Authentication → Users)", &s.Owner},
	} {
		*field.value, err = ask(field.label)
		if err != nil {
			return err
		}
	}
	if s.Password == s.Public || (s.Storage != "" && s.Password == s.Storage) {
		return errors.New("Gunakan sandi PostgreSQL, bukan API key.")
	}
	user, err := s.database()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	if err = verify(ctx, s, user); err != nil {
		return err
	}
	if saveSetup(dir, s, user) != nil {
		return errors.New("Gagal membuat .env. Konfigurasi lama tidak ditimpa.")
	}
	return nil
}
