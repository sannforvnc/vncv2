package main

import (
	"bytes"
	"context"
	"encoding/base64"

	"errors"
	"github.com/jackc/pgx/v5/pgconn"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func sampleSetup() setupInput {
	return setupInput{"https://exampleproject.supabase.co", "sb_publishable_fixture", "sb_secret_fixture", "db.exampleproject.supabase.co", "fixtureonly", owner, "staging"}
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
	run := func(input setupInput, verifyErr error) error {
		fields := []string{input.Public, input.Storage, input.Password, input.Owner}
		return terminalSetup(dir, func(string) (string, error) { v := fields[0]; fields = fields[1:]; return v, nil }, func(_ context.Context, got setupInput, user string) error {
			if user != "postgres.vdyhtavaolqzseitflpz" || got.Host != poolHost || got.Mode != "public" || got.Password != s.Password {
				t.Fatal("wrong credentials")
			}
			return verifyErr
		})
	}
	s.Project = projectURL
	if run(s, invalid) == nil {
		t.Fatal("failed verification accepted")
	}
	if _, e := os.Stat(dir + "/.env"); !os.IsNotExist(e) {
		t.Fatal("failed verification persisted")
	}
	bad := s
	bad.Public = s.Storage
	if run(bad, nil) == nil {
		t.Fatal("secret as public")
	}
	bad = s
	bad.Password += "\nOTHER=1"
	if run(bad, nil) == nil {
		t.Fatal("newline")
	}
	if e := run(s, nil); e != nil {
		t.Fatal(e)
	}
	if saveSetup(dir, s, "postgres") == nil {
		t.Fatal("overwrote existing configuration")
	}
	f, e := os.Stat(dir + "/.env")
	if e != nil || f.Mode().Perm() != 0600 {
		t.Fatal("permissions")
	}
	b, e := os.ReadFile(dir + "/.env")
	if e != nil || bytes.Contains(b, []byte(s.Storage)) {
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
func TestTerminalDiagnostics(t *testing.T) {
	old := client.Transport
	client.Transport = setupAuthFixture{}
	defer func() { client.Transport = old }()
	if e := verifyKeys(t.Context(), sampleSetup()); e != nil {
		t.Fatal(e)
	}
	for _, code := range []string{"28P01", "3D000", "28000", "53300"} {
		err := databaseFailure(&pgconn.PgError{Message: "private details", Code: code})
		if !strings.Contains(err.Error(), code) || strings.Contains(err.Error(), "private") {
			t.Fatal("unsafe diagnostic")
		}
	}
	if err := databaseFailure(errors.New("private details")); strings.Contains(err.Error(), "private") {
		t.Fatal("unsafe error")
	}
	server := httptest.NewTLSServer(http.HandlerFunc(console))
	defer server.Close()
	if e := probeSocket(t.Context(), strings.TrimPrefix(server.URL, "https://"), server.Client()); e != nil {
		t.Fatal(e)
	}
}
