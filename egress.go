package main

import (
	"bufio"
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/time/rate"
)

var endpointPattern = regexp.MustCompile(`^([a-z0-9][a-z0-9-]*\.)+[a-z]{2,}:[1-9][0-9]{0,4}$`)

func permitted(target string) bool {
	if !endpointPattern.MatchString(target) || !slices.Contains(strings.Fields(os.Getenv("J2ME_EGRESS_ALLOW")), target) {
		return false
	}
	host, p, e := net.SplitHostPort(target)
	port, _ := strconv.Atoi(p)
	if e != nil || port > 65535 || port != 80 && port != 443 && port < 1024 || port == 5432 || port == 2375 || port == 2376 || port == 6543 {
		return false
	}
	for _, d := range []string{"localhost", "internal", "local", "zeetasi.cloud", "supabase.co", "supabase.com", "docker.internal"} {
		if host == d || strings.HasSuffix(host, "."+d) {
			return false
		}
	}
	return true
}
func publicGameIP(ip netip.Addr) bool {
	if !ip.Is4() || !ip.IsGlobalUnicast() || ip.IsPrivate() {
		return false
	}
	for _, cidr := range []string{"0.0.0.0/8", "100.64.0.0/10", "169.254.0.0/16", "192.0.0.0/24", "192.0.2.0/24", "198.18.0.0/15", "198.51.100.0/24", "203.0.113.0/24", "240.0.0.0/4", "168.63.129.16/32"} {
		if netip.MustParsePrefix(cidr).Contains(ip) {
			return false
		}
	}
	return true
}
func dialGame(ctx context.Context, target string) (net.Conn, error) {
	host, port, _ := net.SplitHostPort(target)
	ips, e := net.DefaultResolver.LookupNetIP(ctx, "ip4", host)
	if e != nil || len(ips) == 0 {
		return nil, invalid
	}
	local, e := net.InterfaceAddrs()
	if e != nil {
		return nil, e
	}
	for _, ip := range ips {
		if !publicGameIP(ip) {
			return nil, invalid
		}
		for _, addr := range local {
			if n, ok := addr.(*net.IPNet); ok && n.IP.Equal(ip.AsSlice()) {
				return nil, invalid
			}
		}
	}
	return (&net.Dialer{Timeout: 5 * time.Second}).DialContext(ctx, "tcp4", net.JoinHostPort(ips[0].String(), port))
}

type metered struct {
	ctx   context.Context
	limit *rate.Limiter
	out   io.Writer
	bytes int64
}

func (w *metered) Write(p []byte) (int, error) {
	n := 0
	for len(p) > 0 {
		size := min(w.limit.Burst(), len(p))
		if e := w.limit.WaitN(w.ctx, size); e != nil {
			return n, e
		}
		k, e := w.out.Write(p[:size])
		n += k
		w.bytes += int64(k)
		if e != nil {
			return n, e
		}
		if k != size {
			return n, io.ErrShortWrite
		}
		p = p[k:]
	}
	return n, nil
}

type gateway struct {
	endpoints []string
	limiter   *rate.Limiter
	dial      func(context.Context, string) (net.Conn, error)
}

func (g gateway) serve(ctx context.Context, in io.Reader, out io.Writer) (string, int64) {
	limited := &io.LimitedReader{R: in, N: 16384}
	b := bufio.NewReader(limited)
	req, e := http.ReadRequest(b)
	if e != nil {
		return "invalid", 0
	}
	limited.N = 1 << 30
	target := req.Host
	tunnel := req.Method == "CONNECT"
	if !tunnel {
		if req.URL.Scheme != "http" || req.URL.User != nil || req.URL.Host != target || req.Method != "GET" && req.Method != "POST" && req.Method != "HEAD" || req.ContentLength < 0 || req.ContentLength > 1<<20 {
			return "denied", 0
		}
		if !strings.Contains(target, ":") {
			target += ":80"
		}
	}
	if !permitted(target) || !slices.Contains(g.endpoints, target) {
		return "denied", 0
	}
	conn, e := g.dial(ctx, target)
	if e != nil {
		return "dns_or_connect_error", 0
	}
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	defer stop()
	if conn.SetDeadline(time.Now().Add(45*time.Second)) != nil {
		return "error", 0
	}
	up := &metered{ctx: ctx, limit: g.limiter, out: conn}
	down := &metered{ctx: ctx, limit: g.limiter, out: out}
	if tunnel {
		if _, e = io.WriteString(out, "HTTP/1.1 200 OK\r\n\r\n"); e != nil {
			return "error", 0
		}
		done := make(chan struct{})
		go func() { defer close(done); io.Copy(up, b); conn.Close() }()
		_, e = io.Copy(down, conn)
		conn.Close()
		// The caller closes the container pipe to release an idle uploader.
		if c, ok := in.(io.Closer); ok {
			c.Close()
		}
		<-done
	} else {
		req.Close = true
		req.Header.Del("Proxy-Authorization")
		req.Header.Del("Proxy-Connection")
		req.Header.Del("Upgrade")
		req.Header.Set("Connection", "close")
		if e = req.Write(up); e == nil {
			_, e = io.Copy(down, conn)
		}
	}
	total := down.bytes + up.bytes
	if n, ok := e.(net.Error); ok && n.Timeout() {
		return "timeout", total
	}
	if e != nil {
		return "connection_closed", total
	}
	return "completed", total
}

type bridgeStatus struct {
	cancel  context.CancelFunc
	version string
	active  atomic.Bool
}

var bridges sync.Map

func stopBridge(name string) {
	if cancel, ok := bridges.LoadAndDelete(name); ok {
		cancel.(*bridgeStatus).cancel()
	}
}
func startBridge(name, id, version string, endpoints []string, kib int) {
	ctx, cancel := context.WithCancel(context.Background())
	status := &bridgeStatus{cancel: cancel, version: version}
	bridges.Store(name, status)
	g := gateway{endpoints, rate.NewLimiter(rate.Limit(kib*1024), 4096), func(ctx context.Context, target string) (net.Conn, error) {
		c, e := dialGame(ctx, target)
		status.active.Store(e == nil)
		return c, e
	}}
	go func() {
		defer bridges.CompareAndDelete(name, status)
		defer cancel()
		for ctx.Err() == nil {
			result, n := g.listen(ctx, name)
			status.active.Store(false)
			if ctx.Err() != nil {
				return
			}
			var ok bool
			if db.QueryRow(ctx, "select exists(select from j2me_allowed where order_id=$1 and id=$2)", id, version).Scan(&ok) != nil || !ok {
				return
			}
			if _, e := db.Exec(ctx, "insert into j2me_network_events(order_id,version,result,bytes) values($1,$2,$3,$4)", id, version, result, n); e != nil {
				slog.Error("network metrics unavailable")
			}
			time.Sleep(150 * time.Millisecond)
		}
	}()
}

// One loopback connection at a time per instance. No host listener or
// Docker socket in the guest. The guest cannot select any other transport.
func (g gateway) listen(ctx context.Context, name string) (string, int64) {
	ctx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "docker", "exec", "-i", name, "socat", "-T60", "-", "TCP-LISTEN:18080,bind=127.0.0.1,reuseaddr")
	in, e := cmd.StdoutPipe()
	if e != nil {
		return "error", 0
	}
	out, e := cmd.StdinPipe()
	if e != nil {
		return "error", 0
	}
	if cmd.Start() != nil {
		return "error", 0
	}
	result, n := g.serve(ctx, in, out)
	out.Close()
	cmd.Wait()
	return result, n
}
