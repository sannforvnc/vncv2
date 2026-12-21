package main

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"golang.org/x/crypto/ssh"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// Disposable SSH protocol fixture. No execution, forwarding or external dial.
func echoSSH(conn net.Conn, cfg *ssh.ServerConfig) {
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(45 * time.Second))
	c, chs, reqs, e := ssh.NewServerConn(conn, cfg)
	if e != nil {
		return
	}
	defer c.Close()
	go ssh.DiscardRequests(reqs)
	ch := <-chs
	if ch == nil || ch.ChannelType() != "session" {
		return
	}
	stream, rs, e := ch.Accept()
	if e != nil {
		return
	}
	defer stream.Close()
	go func() {
		for r := range rs {
			switch r.Type {
			case "pty-req", "shell":
				r.Reply(true, nil)
			case "window-change":
				stream.Write([]byte("resize"))
			}
		}
	}()
	io.Copy(stream, stream)
}

func consoleFlow(t *testing.T, product int, call func(string, string, any, int) string) {
	ctx, stop := context.WithTimeout(t.Context(), 10*time.Second)
	defer stop()
	_, priv, e := ed25519.GenerateKey(rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	signer, e := ssh.NewSignerFromKey(priv)
	if e != nil {
		t.Fatal(e)
	}
	cfg := &ssh.ServerConfig{PasswordCallback: func(meta ssh.ConnMetadata, b []byte) (*ssh.Permissions, error) {
		if meta.User() != "tester" || string(b) != "fixture-only" {
			return nil, invalid
		}
		return nil, nil
	}}
	cfg.AddHostKey(signer)
	ln, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	old := dialTarget
	dialTarget = func(c context.Context, network, address string) (net.Conn, error) {
		if address != "192.0.2.2:22" {
			return nil, invalid
		}
		return (&net.Dialer{}).DialContext(c, network, ln.Addr().String())
	}
	t.Cleanup(func() { ln.Close(); dialTarget = old })
	go func() {
		for {
			conn, e := ln.Accept()
			if e != nil {
				return
			}
			go echoSSH(conn, cfg)
		}
	}()
	const id = "91000000-0000-4000-8000-000000000001"
	run := func(sql string, args ...any) {
		if _, err := db.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	run("insert into orders(id,product,owner_id,title,amount,cost,live,category,status) values($1,$2,$3,'SSH fixture',100,0,true,'VPS','paid')", id, product, buyer)
	run("insert into subscriptions(order_id,expires) values($1,now()+interval '1 hour')", id)
	run("insert into vps_instances values($1,'DigitalOcean:b','fixture','192.0.2.2',$2,'tester','running')", id, string(ssh.MarshalAuthorizedKey(signer.PublicKey())))
	payload := M{"order": id}
	call(owner, "terminal", payload, 422)
	call(buyer, "terminal", M{"order": id, "address": "192.0.2.2"}, 422)
	ticket := func() string {
		var decoded struct{ Ticket string }
		if json.Unmarshal([]byte(call(buyer, "terminal", payload, 200)), &decoded) != nil || decoded.Ticket == "" {
			t.Fatal("no ticket")
		}
		return decoded.Ticket
	}
	server := httptest.NewTLSServer(http.HandlerFunc(api))
	defer server.Close()
	connect := func(token string) *websocket.Conn {
		ws, _, err := websocket.Dial(ctx, "wss"+strings.TrimPrefix(server.URL, "https")+"/api/console", &websocket.DialOptions{HTTPClient: server.Client(), HTTPHeader: http.Header{"Origin": []string{server.URL}}})
		if err != nil {
			t.Fatal(err)
		}
		if wsjson.Write(ctx, ws, M{"ticket": token, "password": "fixture-only"}) != nil {
			t.Fatal("handshake")
		}
		return ws
	}
	token := ticket()
	ws := connect(token)
	defer ws.CloseNow()
	readText := func(want string) {
		_, b, e := ws.Read(ctx)
		if e != nil || string(b) != want {
			t.Fatal(fmt.Sprintf("expected %s", want), e)
		}
	}
	readText("ready")
	if wsjson.Write(ctx, ws, M{"rows": 40, "cols": 100}) != nil {
		t.Fatal("resize")
	}
	readText("resize")
	if ws.Write(ctx, websocket.MessageBinary, []byte("ping")) != nil {
		t.Fatal("write")
	}
	readText("ping")
	deny := func(token string) {
		other := connect(token)
		defer other.CloseNow()
		if _, _, e := other.Read(ctx); e == nil || ctx.Err() != nil {
			t.Fatal("invalid ticket accepted or timed out")
		}
	}
	deny(token)
	token = ticket()
	run("update vps_instances set state='stopped' where order_id=$1", id)
	deny(token)
	call(buyer, "terminal", payload, 422)
	run("update vps_instances set state='running' where order_id=$1", id)
	run("update subscriptions set revoked=true where order_id=$1", id)
	call(buyer, "terminal", payload, 422)
	if _, _, e := ws.Read(ctx); e == nil || ctx.Err() != nil {
		t.Fatal("revocation did not close session")
	}
	run("update subscriptions set revoked=false where order_id=$1", id)
}
