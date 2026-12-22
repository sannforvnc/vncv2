package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func sampleSetup() setupInput {
	return setupInput{"example-code", "https://exampleproject.supabase.co", "sb_publishable_fixture", "sb_secret_fixture", "db.exampleproject.supabase.co", "fixtureonly", owner, "staging"}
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

func TestSetupBrowser(t *testing.T) {
	if os.Getenv("ZETA_BROWSER") != "1" {
		t.Skip("requires registered Chromium")
	}
	s := sampleSetup()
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
	for field, val := range map[string]string{"code": s.Code, "project": s.Project, "public": s.Public, "owner": s.Owner, "host": s.Host, "password": s.Password} {
		run("fill", "input[name="+field+"]", val)
	}
	run("click", "button")
	run("wait", "--text", "Konfigurasi tersimpan")
}
