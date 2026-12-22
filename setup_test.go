package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func sampleSetup() setupInput {
	return setupInput{"example-code", "https://exampleproject.supabase.co", "sb_publishable_fixture", "sb_secret_fixture", "db.exampleproject.supabase.co", "fixtureonly", owner, "staging"}
}

func TestSpecialDatabasePassword(t *testing.T) {
	s := sampleSetup()
	s.Host = "aws-0-ap-northeast-2.pooler.supabase.com"
	s.Password = "test !#$%&'()*+,/:;<=>?@[\\]^_{|}~ 😀"
	user, err := s.database()
	if err != nil || user != "postgres.exampleproject" {
		t.Fatal("pooler configuration rejected")
	}
	dir := t.TempDir()
	if err = saveSetup(dir, s, user); err != nil {
		t.Fatal(err)
	}
	contents, err := os.ReadFile(dir + "/.env")
	if err != nil || bytes.Contains(contents, []byte(s.Password)) {
		t.Fatal("password not safely serialized")
	}
	var encoded string
	for line := range strings.SplitSeq(string(contents), "\n") {
		if value, ok := strings.CutPrefix(line, "PGPASSWORD_BASE64="); ok {
			encoded = value
		}
	}
	t.Setenv("PGPASSWORD", "")
	t.Setenv("DATABASE_URL", "")
	t.Setenv("PGPASSWORD_BASE64", encoded)
	cfg, err := pgxpool.ParseConfig("")
	if err != nil || applyDatabasePassword(cfg) != nil || cfg.ConnConfig.Password != s.Password {
		t.Fatal("password did not round trip")
	}
	t.Setenv("PGPASSWORD", "legacy")
	if applyDatabasePassword(cfg) == nil {
		t.Fatal("ambiguous passwords accepted")
	}
}

func TestSetup(t *testing.T) {
	s := sampleSetup()
	dir := t.TempDir()
	done := make(chan struct{})
	const host = "127.0.0.1:8787"
	const origin = "http://" + host
	fail := true
	h := setupHandler(host, s.Code, dir, func(ctx context.Context, input setupInput, user string) error {
		if fail {
			return errors.New("database unavailable")
		}
		if user != "postgres" || input != sampleSetup() {
			t.Fatal("wrong inputs")
		}
		return nil
	}, done)
	submit := func(from string, status int) {
		t.Helper()
		raw, _ := json.Marshal(s)
		req := httptest.NewRequest("POST", origin+"/setup", bytes.NewReader(raw))
		req.Header.Set("Origin", from)
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != status || strings.Contains(w.Body.String(), s.Password) || strings.Contains(w.Body.String(), s.Storage) {
			t.Fatalf("unexpected response: %d", w.Code)
		}
	}
	submit("https://example.test", 403)
	s.Code = "wrong"
	submit(origin, 403)
	s = sampleSetup()
	submit(origin, 422)
	if _, e := os.Stat(dir + "/.env"); !os.IsNotExist(e) {
		t.Fatal("failed verification persisted")
	}
	fail = false
	s.Public = s.Storage
	submit(origin, 422)
	s = sampleSetup()
	s.Password += "\nOTHER=1"
	submit(origin, 422)
	s = sampleSetup()
	submit(origin, 200)
	submit(origin, 404)
	if saveSetup(dir, s, "postgres") == nil {
		t.Fatal("overwrote existing configuration")
	}
	f, e := os.Stat(dir + "/.env")
	if e != nil || f.Mode().Perm() != 0600 {
		t.Fatal("permissions")
	}
	b, e := os.ReadFile(dir + "/.env")
	if e != nil || bytes.Contains(b, []byte(s.Storage)) || bytes.Contains(b, []byte(s.Code)) {
		t.Fatal("private data")
	}
	values := map[string]string{}
	for line := range strings.SplitSeq(string(b), "\n") {
		k, v, _ := strings.Cut(line, "=")
		values[k] = v
	}
	t.Setenv("MASTER_KEY_BASE64", values["MASTER_KEY_BASE64"])
	prev := authURL
	defer func() { authURL = prev }()
	authURL = s.Project
	if got, e := storageKey(values["J2ME_STORAGE_SEALED"]); e != nil || got != s.Storage {
		t.Fatal("storage round trip")
	}
	authURL = "https://other.supabase.co"
	if _, e := storageKey(values["J2ME_STORAGE_SEALED"]); e == nil {
		t.Fatal("wrong project accepted")
	}
}
func TestLegacyPublicKey(t *testing.T) {
	for _, role := range []string{"anon", "service_role", "authenticated"} {
		token := "eyJ." + base64.RawURLEncoding.EncodeToString([]byte(`{"role":"`+role+`"}`)) + ".fixture"
		if publicKey(token) != (role == "anon") {
			t.Fatal(role)
		}
	}
}

type setupAuthFixture struct{}

func (setupAuthFixture) RoundTrip(r *http.Request) (*http.Response, error) {
	var body string
	switch r.URL.Path {
	case "/auth/v1/settings":
		body = `{"external":{}}`
	case "/auth/v1/admin/users":
		body = `{"users":[]}`
	default:
		return nil, invalid
	}
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
}
func TestPrepareAndResume(t *testing.T) {
	s := sampleSetup()
	s.Code = strings.Repeat("ab", 32)
	dir := t.TempDir()
	old := client.Transport
	client.Transport = setupAuthFixture{}
	defer func() { client.Transport = old }()
	verified := false
	verify := func(_ context.Context, input setupInput, _ string) error {
		verified = input.Project == s.Project && input.Public == s.Public && input.Storage == s.Storage
		if !verified {
			return invalid
		}
		return nil
	}
	submit := func(path string, s setupInput, restart bool) int {
		t.Helper()
		if restart {
			verified = false
		}
		h := setupHandler("127.0.0.1:8787", strings.Repeat("ab", 32), dir, verify, make(chan struct{}))
		b, _ := json.Marshal(s)
		r := httptest.NewRequest("POST", "http://127.0.0.1:8787"+path, bytes.NewReader(b))
		r.Header.Set("Origin", "http://127.0.0.1:8787")
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if strings.Contains(w.Body.String(), "sb_secret_fixture") {
			t.Fatal("secret returned")
		}
		return w.Code
	}
	if submit("/prepare", s, false) != 200 {
		t.Fatal("prepare")
	}
	if _, e := os.Stat(dir + "/.env"); !os.IsNotExist(e) {
		t.Fatal("database config created early")
	}
	data, e := os.ReadFile(dir + "/supabase.pending")
	if e != nil || bytes.Contains(data, []byte(s.Storage)) {
		t.Fatal("draft not protected")
	}
	next := s
	next.Project, next.Public, next.Storage = "", "", ""
	if submit("/prepare", next, true) != 200 || submit("/setup", next, true) != 200 || !verified {
		t.Fatal("resume")
	}
}
func TestSetupBrowser(t *testing.T) {
	if os.Getenv("ZETA_BROWSER") != "1" {
		t.Skip("requires registered Chromium")
	}
	s := sampleSetup()
	s.Code = strings.Repeat("ab", 32)
	old := client.Transport
	client.Transport = setupAuthFixture{}
	defer func() { client.Transport = old }()
	server := httptest.NewUnstartedServer(nil)
	defer server.Close()
	server.Config.Handler = setupHandler(server.Listener.Addr().String(), s.Code, t.TempDir(), func(context.Context, setupInput, string) error { return nil }, make(chan struct{}))
	server.Start()
	run := func(args ...string) {
		t.Helper()
		if err := exec.CommandContext(t.Context(), "coderabbit-agent-browser", args...).Run(); err != nil {
			t.Fatal(args[0], err)
		}
	}
	run("open", server.URL)
	run("wait", "form")
	for field, val := range map[string]string{"code": s.Code, "project": s.Project, "public": s.Public, "storage": s.Storage} {
		run("fill", "input[name="+field+"]", val)
	}
	run("click", "button[value=prepare]")
	run("wait", "input[name=host]")
	for field, val := range map[string]string{"owner": s.Owner, "host": s.Host, "password": s.Password} {
		run("fill", "input[name="+field+"]", val)
	}
	run("click", "button[value=activate]")
	run("wait", "--text", "Konfigurasi tersimpan")
}
