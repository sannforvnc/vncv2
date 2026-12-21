package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestHealthTLS(t *testing.T) {
	s := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/bad" {
			http.Error(w, "unavailable", 503)
			return
		}
		w.Write([]byte(`{"database":"ok"}`))
	}))
	defer s.Close()
	for path, health := range map[string]string{"/": "DB OK", "/bad": "Gagal"} {
		res, e := s.Client().Get(s.URL + path)
		if e != nil {
			t.Fatal(e)
		}
		var d domainResult
		d.readHealth(res)
		res.Body.Close()
		if d.Expires == nil || !d.Expires.Equal(s.Certificate().NotAfter) || d.Health != health {
			t.Fatalf("%+v", d)
		}
	}
}
func TestPublicRoutes(t *testing.T) {
	if os.Getenv("ZETA_CHECK_DOMAINS") != "1" {
		t.Skip("explicit public health check only")
	}
	ds, e := domains(t.Context())
	if e != nil {
		t.Fatal(e)
	}
	for _, d := range ds {
		t.Log(d.Host, d.DNS, d.HTTPS, d.Health)
		if d.Health != "DB OK" {
			t.Fail()
		}
	}
}
