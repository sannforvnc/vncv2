package main

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"sync"
	"time"
)

var routes = []struct{ host, service string }{
	{"zetacloud", "Marketplace"}, {"admin", "Admin"}, {"api-zetav1", "API"}, {"login", "Login"}, {"console", "Console"}, {"vnc", "Emulator"},
}

type domainResult struct {
	Host, Service, DNS, HTTPS, Health string
	Checked                           time.Time
	Expires                           *time.Time
}

func checkRoute(ctx context.Context, host, service string) domainResult {
	d := domainResult{Host: host, Service: service, DNS: "Gagal", HTTPS: "Belum diuji", Health: "Belum diuji", Checked: time.Now().UTC()}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	addrs, e := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
	if e != nil || len(addrs) == 0 {
		return d
	}
	d.DNS = "Terjawab"
	for _, a := range addrs {
		a = a.Unmap()
		if !a.IsGlobalUnicast() || a.IsPrivate() {
			d.HTTPS = "Alamat nonpublik"
			return d
		}
	}
	// Fixed domains only. Pin the resolved destination while retaining SNI and certificate validation.
	tr := &http.Transport{DisableKeepAlives: true, DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, network, net.JoinHostPort(addrs[0].String(), "443"))
	}}
	defer tr.CloseIdleConnections()
	c := &http.Client{Transport: tr, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	req, e := http.NewRequestWithContext(ctx, "GET", "https://"+host+"/api/health", nil)
	d.HTTPS = "Gagal"
	if e != nil {
		return d
	}
	res, e := c.Do(req)
	if e != nil {
		return d
	}
	defer res.Body.Close()
	d.readHealth(res)
	return d
}
func (d *domainResult) readHealth(res *http.Response) {
	if res.TLS == nil || len(res.TLS.VerifiedChains) == 0 || len(res.TLS.PeerCertificates) == 0 {
		return
	}
	d.Expires = &res.TLS.PeerCertificates[0].NotAfter
	d.HTTPS = "Terverifikasi"
	d.Health = "Gagal"
	var body struct{ Database string }
	data, e := io.ReadAll(io.LimitReader(res.Body, 1025))
	if e == nil && len(data) <= 1024 && res.StatusCode == 200 && json.Unmarshal(data, &body) == nil && body.Database == "ok" {
		d.Health = "DB OK"
	}
}

var routeCache struct {
	sync.Mutex
	results []domainResult
	until   time.Time
}

func domains(ctx context.Context) ([]domainResult, error) {
	routeCache.Lock()
	defer routeCache.Unlock()
	if time.Now().Before(routeCache.until) {
		return routeCache.results, nil
	}
	out := make([]domainResult, len(routes))
	var wg sync.WaitGroup
	for i, r := range routes {
		wg.Go(func() { out[i] = checkRoute(ctx, r.host+".zeetasi.cloud", r.service) })
	}
	wg.Wait()
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	routeCache.results = out
	routeCache.until = time.Now().Add(time.Minute)
	return out, nil
}
