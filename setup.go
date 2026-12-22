package main

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	_ "embed"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed setup.html
var setupHTML string

type setupInput struct {
	Code, Project, Public, Storage, Host, Password, Owner, Mode string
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

const caFile = "/etc/ssl/certs/ca-certificates.crt"

func verifyKeys(ctx context.Context, s setupInput) error {
	if !supabaseCheck(ctx, s.Project, s.Public, false) {
		return errors.New("Supabase Auth gagal. Periksa URL dan kunci publik.")
	}
	if s.Storage != "" && !supabaseCheck(ctx, s.Project, s.Storage, true) {
		return errors.New("Kunci server Supabase tidak dapat diverifikasi.")
	}
	return nil
}
func verifySetup(ctx context.Context, s setupInput, user string) error {
	if e := verifyKeys(ctx, s); e != nil {
		return e
	}
	u := url.URL{Scheme: "postgresql", Host: s.Host + ":5432", Path: "/postgres", User: url.UserPassword(user, s.Password), RawQuery: "sslmode=verify-full&sslrootcert=" + caFile}
	conn, e := pgx.Connect(ctx, u.String())
	if e != nil {
		return errors.New("Koneksi PostgreSQL gagal. Periksa host, sandi, TLS dan izin IP VPS.")
	}
	defer conn.Close(ctx)
	var fresh, confirmed bool
	e = conn.QueryRow(ctx, "select to_regnamespace('zeta') is null, exists(select from auth.users where id=$1 and email_confirmed_at is not null)", s.Owner).Scan(&fresh, &confirmed)
	if e != nil || !confirmed {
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

// The installer-generated code and the draft are separate root-only files.
func setupDraft(dir, code string, candidate *setupInput) (setupInput, error) {
	var draft setupInput
	key, e := hex.DecodeString(code)
	if e != nil {
		return draft, invalid
	}
	box, e := keyBox(base64.StdEncoding.EncodeToString(key))
	if e != nil {
		return draft, invalid
	}
	path := filepath.Join(dir, "supabase.pending")
	if candidate == nil {
		sealed, e := os.ReadFile(path)
		if e != nil {
			return draft, e
		}
		raw, e := box.Open(nil, nil, sealed, []byte("supabase.pending"))
		if e != nil {
			return draft, e
		}
		e = json.Unmarshal(raw, &draft)
		return draft, e
	}
	raw, e := json.Marshal(setupInput{Project: candidate.Project, Public: candidate.Public, Storage: candidate.Storage})
	if e != nil {
		return draft, e
	}
	f, e := os.CreateTemp(dir, ".supabase-")
	if e != nil {
		return draft, e
	}
	defer os.Remove(f.Name())
	_, e = f.Write(box.Seal(nil, nil, raw, []byte("supabase.pending")))
	closeErr := f.Close()
	if e != nil || closeErr != nil {
		return draft, invalid
	}
	return draft, os.Rename(f.Name(), path)
}

func setupHandler(host, code, dir string, verify func(context.Context, setupInput, string) error, done chan struct{}) http.Handler {
	var mu sync.Mutex
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; script-src 'self'; connect-src 'self'; frame-ancestors 'none'; form-action 'none'; base-uri 'none'")
		if r.Host != host {
			http.NotFound(w, r)
			return
		}
		if r.Method == "GET" && r.URL.Path == "/" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			io.WriteString(w, setupHTML)
			return
		}
		if r.Method == "GET" && r.URL.Path == "/setup-health" {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if r.Method == "GET" && r.URL.Path == "/setup.js" {
			w.Header().Set("Content-Type", "text/javascript")
			io.WriteString(w, setupJS)
			return
		}
		var s setupInput
		if r.Method != "POST" || (r.URL.Path != "/setup" && r.URL.Path != "/prepare" && r.URL.Path != "/retry") || r.Header.Get("Origin") != "http://"+host || r.Header.Get("Content-Type") != "application/json" || json.NewDecoder(http.MaxBytesReader(w, r.Body, 16384)).Decode(&s) != nil || subtle.ConstantTimeCompare([]byte(s.Code), []byte(code)) != 1 {
			http.Error(w, "Periksa kode pemasangan di terminal VPS.", 403)
			return
		}
		if !mu.TryLock() {
			http.Error(w, "Setup sedang diproses.", 409)
			return
		}
		defer mu.Unlock()
		select {
		case <-done:
			http.NotFound(w, r)
			return
		default:
		}
		ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
		defer cancel()
		if r.URL.Path == "/retry" {
			if _, e := os.Stat(filepath.Join(dir, ".env")); e != nil {
				http.Error(w, "Simpan konfigurasi database terlebih dahulu.", 422)
				return
			}
			if _, e := os.Stat(filepath.Join(dir, "configured")); !os.IsNotExist(e) {
				http.NotFound(w, r)
				return
			}
			if e := requestActivation(dir); e != nil {
				http.Error(w, "Aktivasi tidak dapat dijadwalkan.", 500)
				return
			}
			io.WriteString(w, "Aktivasi dijadwalkan. Periksa kembali dashboard ZetaCloud.")
			return
		}
		if _, e := os.Lstat(filepath.Join(dir, ".env")); !os.IsNotExist(e) {
			http.Error(w, "Setup sudah disimpan. Cek status aktivasi di VPS.", 409)
			return
		}
		if r.URL.Path == "/prepare" {
			if s.Project == "" && s.Public == "" && s.Storage == "" {
				if _, e := setupDraft(dir, code, nil); e != nil {
					http.Error(w, "Isi data Supabase terlebih dahulu.", 422)
					return
				}
			} else {
				e := s.keys()
				if e == nil {
					e = verifyKeys(ctx, s)
				}
				if e != nil {
					http.Error(w, e.Error(), 422)
					return
				}
				if _, e = setupDraft(dir, code, &s); e != nil {
					http.Error(w, "Gagal menyimpan konfigurasi.", 500)
					return
				}
			}
			io.WriteString(w, "Supabase tersimpan. Database dapat dikonfigurasi sekarang atau nanti.")
			return
		}
		if s.Project == "" && s.Public == "" && s.Storage == "" {
			d, e := setupDraft(dir, code, nil)
			if e != nil {
				http.Error(w, "Isi data Supabase terlebih dahulu.", 422)
				return
			}
			s.Project, s.Public, s.Storage = d.Project, d.Public, d.Storage
		}
		user, e := s.database()
		if e == nil {
			e = verify(ctx, s, user)
		}
		if e != nil {
			http.Error(w, e.Error(), 422)
			return
		}
		if saveSetup(dir, s, user) != nil {
			http.Error(w, "Konfigurasi tidak dapat dibuat atau sudah tersedia.", 409)
			return
		}
		if _, e := os.Stat(filepath.Join(dir, "setup.code")); e == nil {
			if e = requestActivation(dir); e != nil {
				http.Error(w, "Konfigurasi tersimpan. Klik Coba aktivasi lagi.", 500)
				return
			}
		} else {
			close(done)
		}
		io.WriteString(w, "Konfigurasi tersimpan. Aktivasi dan migrasi berjalan otomatis. Buka http://127.0.0.1:8080 setelah layanan siap.")
	})
}
func requestActivation(dir string) error {
	f, e := os.OpenFile(filepath.Join(dir, "activate.request"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if os.IsExist(e) {
		return nil
	}
	if e != nil {
		return e
	}
	return f.Close()
}

func runSetup(persistent bool) error {
	const dir = "/etc/zetacloud"
	for _, name := range []string{".env", "runtime.env"} {
		if _, err := os.Lstat(filepath.Join(dir, name)); !os.IsNotExist(err) {
			return invalid
		}
	}
	const host = "127.0.0.1:8787"
	ln, e := net.Listen("tcp", host)
	if e != nil {
		return e
	}
	key := make([]byte, 32)
	rand.Read(key)
	code := hex.EncodeToString(key)
	done := make(chan struct{})
	srv := http.Server{Handler: setupHandler(host, code, dir, verifySetup, done), ReadTimeout: 10 * time.Second, WriteTimeout: 40 * time.Second, IdleTimeout: 15 * time.Second}
	if persistent {
		raw, e := os.ReadFile(filepath.Join(dir, "setup.code"))
		if e != nil {
			return e
		}
		code = strings.TrimSpace(string(raw))
		if b, e := hex.DecodeString(code); e != nil || len(b) != 32 {
			return invalid
		}
		srv.Handler = setupHandler(host, code, dir, verifySetup, done)
		return srv.Serve(ln)
	}
	tty, e := os.OpenFile("/dev/tty", os.O_WRONLY, 0)
	if e != nil {
		return e
	}
	defer tty.Close()
	fmt.Fprintf(tty, "First-Time Setup • 15 menit\nDi komputer Anda: ssh -N -L 8787:127.0.0.1:8787 USER@IP_VPS\nBuka http://%s/ • Kode sekali pakai: %s\n", host, code)
	result := make(chan error, 1)
	go func() { result <- srv.Serve(ln) }()
	select {
	case <-done:
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return srv.Shutdown(ctx)
	case <-time.After(15 * time.Minute):
		srv.Close()
		return invalid
	case e := <-result:
		return e
	}
}

const setupJS = `
const form = document.querySelector('form'), message = document.querySelector('output');
const keys = document.querySelector('#keys'), database = document.querySelector('#database');
const ready = document.querySelector('#ready');
form.onsubmit = async event => {
 event.preventDefault();
 const button = event.submitter;
 button.disabled = true;
 message.textContent = 'Memeriksa koneksi…';
 const action = button.value;
 const prepare = action === 'prepare';
 try {
  const data = Object.fromEntries(new FormData(form));
  const res = await fetch(prepare ? '/prepare' : action === 'retry' ? '/retry' : '/setup',{
   method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(data)
  });
  message.textContent = await res.text();
  if(res.ok && prepare) {
   keys.querySelectorAll('input').forEach(field => field.value = '');
   keys.disabled = true; keys.hidden = true;
   database.disabled = false; database.hidden = false;
  } else if(res.ok) {
   keys.hidden = true; database.hidden = true; ready.hidden = false;
  }
 } catch {message.textContent = 'Dashboard tidak dapat dijangkau. Periksa tunnel SSH.'}
 button.disabled = false;
};
document.querySelector('#pause').onclick = () => {
 keys.hidden = false; keys.disabled = false;
 database.hidden = true; database.disabled = true;
 message.textContent = 'Database dilewati. Kembali ke sini untuk melanjutkan.';
};`
