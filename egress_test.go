package main

import (
	"context"
	"golang.org/x/time/rate"
	"io"
	"net/netip"
	"testing"
	"time"
)

func TestGamePolicy(t *testing.T) {
	t.Setenv("J2ME_EGRESS_ALLOW", "games.example.com:443 games.example.com:5432 api.zeetasi.cloud:443 *.example.com:80")
	if !permitted("games.example.com:443") {
		t.Fatal("expected exact rule")
	}
	for _, host := range []string{"games.example.com:5432", "api.zeetasi.cloud:443", "*.example.com:80", "games.example.com:80"} {
		if permitted(host) {
			t.Errorf("unexpected rule %s", host)
		}
	}
	for _, ip := range []string{"127.0.0.1", "10.0.0.1", "192.168.2.1", "169.254.169.254", "::1", "100.64.0.1", "198.18.0.1", "168.63.129.16"} {
		if publicGameIP(netip.MustParseAddr(ip)) {
			t.Errorf("not public game IP: %s", ip)
		}
	}
}
func TestStreamBudget(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	m := metered{ctx: ctx, limit: rate.NewLimiter(8192, 4096), out: io.Discard}
	if n, e := m.Write(make([]byte, 8192)); n != 4096 || e == nil || m.bytes != 4096 {
		t.Fatal(n, e, m.bytes)
	}
}
