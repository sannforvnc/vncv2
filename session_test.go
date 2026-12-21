package main

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/coder/websocket"
	"golang.org/x/time/rate"
	"io"
	"mime/multipart"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func sessionFlow(t *testing.T, order string) {
	ctx := t.Context()
	jar, e := os.ReadFile(os.Getenv("ZETA_PROBE"))
	if e != nil {
		t.Fatal(e)
	}
	game := libraryFlow(t, order, jar)
	defer func() {
		if stopContainer("zeta-session-"+order) != nil {
			t.Error("cleanup failed")
		}
		if exec.Command("docker", "volume", "rm", "zeta-rms-"+order+"-"+game).Run() != nil {
			t.Error("volume cleanup failed")
		}
	}()
	act := func(who, action string, status int) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest("POST", "/api/play", strings.NewReader(fmt.Sprintf(`{"action":%q,"order":%q,"game":%q}`, action, order, game)))
		req.Header.Set("Authorization", "Bearer "+who)
		w := httptest.NewRecorder()
		api(w, req)
		if w.Code != status {
			t.Fatalf("%s: got %d", action, w.Code)
		}
		return w
	}
	act(owner, "start", 422)
	if os.Getenv("ZETA_FIXED_PROBE") == "1" {
		// This exercises only the display gateway with our compiled fixture.
		// It never accepts a customer archive or starts a saleable session.
		name := "zeta-session-" + order
		cmd := exec.CommandContext(ctx, "docker", "run", "-d", "--name", name, "-e", "JAVA_TOOL_OPTIONS=-Djavax.net.ssl.trustStore=/tmp/probe.store -Djavax.net.ssl.trustStorePassword=changeit", "--network", "none", "--cap-drop", "ALL", "--security-opt", "no-new-privileges", "--user", "10001:10001", "--ulimit", "nproc=96:96", "--ulimit", "cpu=45:45", "--ulimit", "fsize=1048576:1048576", "--read-only", "--tmpfs", "/tmp:rw,noexec,nosuid,size=32m,mode=1777", "-v", "zeta-rms-"+order+"-"+game+":/rms", emulatorImage)
		if out, e := cmd.CombinedOutput(); e != nil {
			t.Fatal("probe", string(out))
		}
		proof := networkProbe(t, name)
		if docker(ctx, jar, "exec", "-i", name, "sh", "-c", "cat >/tmp/incoming && mv /tmp/incoming /tmp/game.jar") != nil {
			t.Fatal("probe transfer")
		}
		if docker(ctx, nil, "exec", name, "sh", "-c", "for n in $(seq 1 60); do socat -T1 - TCP:127.0.0.1:5900 </dev/null && exit 0; sleep .1; done; exit 1") != nil {
			t.Fatal("probe VNC unavailable")
		}
		proof()
		if _, e = db.Exec(ctx, "insert into emulator_sessions(order_id,owner_id,game) values($1,$2,$3)", order, buyer, game); e != nil {
			t.Fatal(e)
		}
	} else {
		if !runtimeReady(ctx) {
			t.Fatal("cgroup readiness")
		}
		act(buyer, "start", 200)
	}
	cookies := act(buyer, "connect", 200).Result().Cookies()
	if len(cookies) != 1 {
		t.Fatal("missing ticket")
	}
	s := httptest.NewServer(http.HandlerFunc(api))
	defer s.Close()
	headers := http.Header{"Origin": {s.URL}, "Cookie": {cookies[0].String()}}
	target := "ws" + s.URL[4:] + "/api/display"
	ws, _, e := websocket.Dial(ctx, target, &websocket.DialOptions{HTTPHeader: headers})
	if e != nil {
		t.Fatal(e)
	}
	conn := websocket.NetConn(ctx, ws, websocket.MessageBinary)
	conn.SetReadDeadline(time.Now().Add(10 * time.Second))
	data := make([]byte, 12)
	if _, e = io.ReadFull(conn, data); e != nil || !strings.HasPrefix(string(data), "RFB ") {
		t.Fatal("missing RFB greeting", e)
	}
	ws.CloseNow()
	if duplicate, _, e := websocket.Dial(ctx, target, &websocket.DialOptions{HTTPHeader: headers}); e == nil {
		duplicate.CloseNow()
		t.Fatal("reused ticket")
	}
	if os.Getenv("ZETA_TOUCH") == "1" {
		browserFlow(t, buyer, true)
	}
	req := httptest.NewRequest("POST", "/api/admin/library", strings.NewReader(fmt.Sprintf(`{"action":"disable","id":%q}`, game)))
	req.Header.Set("Authorization", "Bearer "+owner)
	w := httptest.NewRecorder()
	api(w, req)
	var remaining int
	if w.Code != 200 || db.QueryRow(ctx, "select count(*) from emulator_sessions where game=$1", game).Scan(&remaining) != nil || remaining != 0 {
		t.Fatal("emergency shutdown", w.Code)
	}
	act(buyer, "connect", 422)
	act(buyer, "start", 422)
	act(buyer, "stop", 200)
}

type fixtureObjects map[string][]byte

func (f fixtureObjects) RoundTrip(r *http.Request) (*http.Response, error) {
	if !strings.HasPrefix(r.URL.Path, "/storage/v1/") {
		return mockAPI{}.RoundTrip(r)
	}
	key := strings.TrimPrefix(strings.TrimPrefix(r.URL.Path, "/storage/v1/object/"), "sign/")
	var data []byte
	if r.Method == "POST" {
		if r.Header.Get("apikey") != "fixture" {
			return nil, invalid
		}
		if strings.Contains(r.URL.Path, "/sign/") {
			data, _ = json.Marshal(M{"signedURL": "/object/sign/" + key + "?token=test"})
		} else {
			f[key], _ = io.ReadAll(r.Body)
		}
	} else if r.URL.Query().Get("token") == "test" {
		data = f[key]
	} else {
		return nil, invalid
	}
	return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(data))}, nil
}
func libraryFlow(t *testing.T, order string, jar []byte) string {
	t.Helper()
	t.Setenv("J2ME_STORAGE_KEY", "fixture")
	old := client.Transport
	client.Transport = fixtureObjects{}
	orig := checks
	t.Cleanup(func() { checks = orig; client.Transport = old })
	// The fixed probe has no untrusted input. Exercise real container parsing,
	// replacing only unavailable antivirus and quota-limited sandbox with fixtures.
	checks.av = func(context.Context, []byte) error { return nil }
	if os.Getenv("ZETA_FIXED_PROBE") == "1" {
		checks.test = checks.av
		checks.inspect = func(ctx context.Context, p gamePackage) (gamePackage, error) {
			data, _ := json.Marshal(p)
			cmd := exec.CommandContext(ctx, "docker", "run", "--rm", "-i", "--network", "none", "--user", "10001:10001", "--read-only", "--cap-drop", "ALL", "--security-opt", "no-new-privileges", "--ulimit", "nproc=96:96", "--ulimit", "cpu=10:10", "--entrypoint", "/opt/jarcheck", emulatorImage)
			cmd.Stdin = bytes.NewReader(data)
			b, e := cmd.Output()
			if e != nil {
				return p, e
			}
			e = json.Unmarshal(b, &p)
			return p, e
		}
	}
	jad := []byte(fmt.Sprintf("MIDlet-Name: ZetaProbe\nMIDlet-Version: 1.0.0\nMIDlet-Vendor: ZetaCloud\nMIDlet-Jar-URL: probe.jar\nMIDlet-Jar-Size: %d\n", len(jar)))
	var pack bytes.Buffer
	z := zip.NewWriter(&pack)
	for name, data := range map[string][]byte{"probe.jar": jar, "probe.jad": jad} {
		w, e := z.Create(name)
		if e != nil {
			t.Fatal(e)
		}
		w.Write(data)
	}
	z.Close()
	send := func(actor, path string, data []byte, mime string, status int) string {
		t.Helper()
		method := "POST"
		if data == nil {
			method = "GET"
		}
		req := httptest.NewRequest(method, "/api/"+path, bytes.NewReader(data))
		req.Header.Set("Content-Type", mime)
		req.Header.Set("Authorization", "Bearer "+actor)
		w := httptest.NewRecorder()
		api(w, req)
		if w.Code != status {
			t.Fatalf("%s %d %s", path, w.Code, w.Body.String())
		}
		return w.Body.String()
	}
	upload := func(actor, name string, file, descriptor []byte, status int) (string, string) {
		t.Helper()
		var b bytes.Buffer
		form := multipart.NewWriter(&b)
		form.WriteField("title", "Probe")
		form.WriteField("version", "1.0.0")
		part, _ := form.CreateFormFile("jar", name)
		part.Write(file)
		if descriptor != nil {
			part, _ = form.CreateFormFile("jad", "probe.jad")
			part.Write(descriptor)
		}
		form.Close()
		res := send(actor, "admin/library", b.Bytes(), form.FormDataContentType(), status)
		var v struct{ ID, State string }
		json.Unmarshal([]byte(res), &v)
		return v.ID, v.State
	}
	upload(buyer, "probe.jar", jar, nil, 403)
	send(buyer, "games", jar, "application/java-archive", 403)
	id, bad := upload(owner, "bad.jar", []byte("bad"), nil, 200)
	if bad != "QUARANTINED" {
		t.Fatal(bad)
	}
	act := func(id, action string, status int) {
		send(owner, "admin/library", []byte(fmt.Sprintf(`{"action":%q,"id":%q,"note":"Reviewed fixture"}`, action, id)), "application/json", status)
	}
	act(id, "publish", 422)
	if _, state := upload(owner, "probe.jar", jar, jad, 200); state != "SCANNING" {
		t.Fatal("JAR/JAD", state)
	}
	game, state := upload(owner, "pack.zip", pack.Bytes(), nil, 200)
	if state != "SCANNING" {
		t.Fatal("ZIP", state)
	}
	list := "games?order=" + order
	if strings.Contains(send(buyer, list, nil, "", 200), "Probe") {
		t.Fatal("premature exposure")
	}
	act(game, "publish", 422)
	act(game, "approve", 200)
	act(game, "publish", 200)
	if !strings.Contains(send(buyer, list, nil, "", 200), game) || strings.Contains(send(owner, list, nil, "", 200), game) {
		t.Fatal("entitlement")
	}
	if _, e := fetchGame(t.Context(), game+"/jar", hashGame(jar)); e != nil {
		t.Fatal(e)
	}
	send(owner, "admin/library", nil, "", 200)
	return game
}

func networkProbe(t *testing.T, name string) func() {
	t.Helper()
	t.Setenv("J2ME_EGRESS_ALLOW", "example.com:80 example.com:443 example.com:9090")
	// No external requests: the test transport maps only to our own listeners.
	done := make(chan string, 3)
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Connection", "close")
		w.Write([]byte("Z"))
		done <- r.URL.Path
	})
	plain := httptest.NewServer(handler)
	secure := httptest.NewTLSServer(handler)
	tcp, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	go func() {
		c, e := tcp.Accept()
		if e != nil {
			return
		}
		defer c.Close()
		c.SetDeadline(time.Now().Add(10 * time.Second))
		var b [1]byte
		if _, e = io.ReadFull(c, b[:]); e == nil && b[0] == 'Z' {
			done <- "tcp"
		}
	}()
	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(func() { cancel(); plain.Close(); secure.Close(); tcp.Close() })
	if docker(ctx, secure.Certificate().Raw, "exec", "-i", name, "sh", "-c", "cat >/tmp/test.der && keytool -importcert -noprompt -file /tmp/test.der -keystore /tmp/probe.store -storepass changeit") != nil {
		t.Fatal("fixture trust")
	}
	g := gateway{strings.Fields(os.Getenv("J2ME_EGRESS_ALLOW")), rate.NewLimiter(65536, 4096), func(c context.Context, target string) (net.Conn, error) {
		addr := map[string]string{"example.com:80": plain.Listener.Addr().String(), "example.com:443": secure.Listener.Addr().String(), "example.com:9090": tcp.Addr().String()}[target]
		return (&net.Dialer{}).DialContext(c, "tcp", addr)
	}}
	go func() {
		for ctx.Err() == nil {
			g.listen(ctx, name)
		}
	}()
	return func() {
		for _, want := range []string{"/plain", "/secure", "tcp"} {
			select {
			case got := <-done:
				if got != want {
					t.Fatalf("got %s, want %s", got, want)
				}
			case <-time.After(12 * time.Second):
				logs, _ := exec.Command("docker", "logs", name).CombinedOutput()
				t.Fatalf("MIDlet missing %s: %.1600s", want, logs[max(0, len(logs)-1600):])
			}
		}
		cancel()
	}
}
