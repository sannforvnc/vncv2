package main

import (
	"bytes"
	"fmt"
	"github.com/coder/websocket"
	"io"
	"mime/multipart"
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
	if e != nil || !validGame(jar) || validGame([]byte("not a game")) {
		t.Fatal("invalid fixture")
	}
	var b bytes.Buffer
	form := multipart.NewWriter(&b)
	if e = form.WriteField("title", "Probe"); e != nil {
		t.Fatal(e)
	}
	part, e := form.CreateFormFile("jar", "probe.jar")
	if e != nil {
		t.Fatal(e)
	}
	part.Write(jar)
	form.Close()
	r := httptest.NewRequest("POST", "/api/games", &b)
	r.Header.Set("Content-Type", form.FormDataContentType())
	r.Header.Set("Authorization", "Bearer "+buyer)
	w := httptest.NewRecorder()
	api(w, r)
	if w.Code != 200 {
		t.Fatal("upload", w.Code)
	}
	var game string
	if e = db.QueryRow(ctx, "select id from games where owner_id=$1", buyer).Scan(&game); e != nil {
		t.Fatal(e)
	}
	defer func() {
		if stopContainer("zeta-session-"+order) != nil {
			t.Error("cleanup failed")
		}
		if exec.Command("docker", "volume", "rm", "zeta-rms-"+game).Run() != nil {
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
		cmd := exec.CommandContext(ctx, "docker", "run", "-d", "--name", name, "--network", "none", "--cap-drop", "ALL", "--security-opt", "no-new-privileges", "--user", "10001:10001", "--ulimit", "nproc=96:96", "--ulimit", "cpu=45:45", "--ulimit", "fsize=1048576:1048576", "--read-only", "--tmpfs", "/tmp:rw,noexec,nosuid,size=32m,mode=1777", "-v", "zeta-rms-"+game+":/rms", emulatorImage)
		if out, e := cmd.CombinedOutput(); e != nil {
			t.Fatal("probe", string(out))
		}
		if docker(ctx, jar, "exec", "-i", name, "sh", "-c", "cat >/tmp/incoming && mv /tmp/incoming /tmp/game.jar") != nil {
			t.Fatal("probe transfer")
		}
		if docker(ctx, nil, "exec", name, "sh", "-c", "for n in $(seq 1 60); do socat -T1 - TCP:127.0.0.1:5900 </dev/null && exit 0; sleep .1; done; exit 1") != nil {
			t.Fatal("probe VNC unavailable")
		}
		if _, e = db.Exec(ctx, "insert into emulator_sessions(order_id,owner_id,game) values($1,$2,$3)", order, buyer, game); e != nil {
			t.Fatal(e)
		}
	} else {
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
	act(buyer, "stop", 200)
}
