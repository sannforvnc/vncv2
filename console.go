package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"golang.org/x/crypto/ssh"
)

func issueTerminal(r *http.Request, u user) (any, error) {
	var x struct{ Order string }
	if read(r, &x) != nil || len(x.Order) != 36 {
		return nil, invalid
	}
	ctx := r.Context()
	tx, e := db.Begin(ctx)
	if e != nil {
		return nil, e
	}
	defer tx.Rollback(ctx)
	if _, e = tx.Exec(ctx, "delete from console_tickets where expires<=now()"); e != nil {
		return nil, e
	}
	ticket := rand.Text()
	sum := sha256.Sum256([]byte(ticket))
	tag, e := tx.Exec(ctx, `insert into console_tickets select $1,owner_id,order_id,least(expires,now()+interval '20 seconds') from console_targets where order_id=$2 and owner_id=$3`, sum[:], x.Order, u.ID)
	if e != nil || tag.RowsAffected() != 1 {
		return nil, invalid
	}
	return M{"ticket": ticket}, audit(ctx, tx, u, "console.ticket", M{"order": x.Order})
}

type target struct {
	order, owner, address, key, login string
	expires                           time.Time
}

func (t target) log(action string) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if _, e := db.Exec(ctx, "insert into audit_logs(actor,action,detail) values($1,$2,$3)", t.owner, "console."+action, M{"order": t.order}); e != nil {
		slog.Error("console audit unavailable")
	}
}

func console(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Origin") == "" || (r.TLS == nil && r.Header.Get("X-Forwarded-Proto") != "https") {
		http.Error(w, "HTTPS required", 403)
		return
	}
	ws, e := websocket.Accept(w, r, nil)
	if e != nil {
		return
	}
	defer ws.CloseNow()
	ws.SetReadLimit(8192)
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Minute)
	defer cancel()
	handshake, stop := context.WithTimeout(ctx, 15*time.Second)
	defer stop()
	var hello struct{ Ticket, Password string }
	if wsjson.Read(handshake, ws, &hello) != nil || hello.Ticket == "" || hello.Password == "" {
		return
	}
	sum := sha256.Sum256([]byte(hello.Ticket))
	var t target
	e = db.QueryRow(handshake, `with claim as (delete from console_tickets where digest=$1 and expires>now() returning order_id,owner_id)
 select order_id,owner_id,address,host_key,login,expires from claim join console_targets using(order_id,owner_id)`, sum[:]).Scan(&t.order, &t.owner, &t.address, &t.key, &t.login, &t.expires)
	if e != nil {
		return
	}
	addr, e := netip.ParseAddr(t.address)
	pinned, _, _, rest, err := ssh.ParseAuthorizedKey([]byte(t.key))
	if e != nil || err != nil || len(rest) > 0 || !addr.Is4() || addr.IsPrivate() || !addr.IsGlobalUnicast() {
		return
	}
	ctx, end := context.WithDeadline(ctx, t.expires)
	defer end()
	endpoint := net.JoinHostPort(t.address, "22")
	raw, e := dialTarget(handshake, "tcp", endpoint)
	if e != nil {
		t.log("unreachable")
		return
	}
	defer raw.Close()
	cleanup := context.AfterFunc(ctx, func() { raw.Close() })
	defer cleanup()
	deadline, _ := handshake.Deadline()
	if raw.SetDeadline(deadline) != nil {
		return
	}
	conn, chans, reqs, e := ssh.NewClientConn(raw, endpoint, &ssh.ClientConfig{
		User: t.login, Auth: []ssh.AuthMethod{ssh.Password(hello.Password)}, HostKeyCallback: ssh.FixedHostKey(pinned),
	})
	hello = struct{ Ticket, Password string }{}
	if e != nil {
		t.log("rejected")
		return
	}
	client := ssh.NewClient(conn, chans, reqs)
	defer client.Close()
	session, e := client.NewSession()
	if e != nil {
		return
	}
	defer session.Close()
	stdin, e := session.StdinPipe()
	if e != nil {
		return
	}
	writer := termOutput{ctx, ws}
	session.Stdout = writer
	session.Stderr = writer
	if session.RequestPty("xterm-256color", 24, 80, ssh.TerminalModes{}) != nil || session.Shell() != nil || raw.SetDeadline(time.Time{}) != nil {
		return
	}
	t.log("opened")
	defer t.log("closed")
	if ws.Write(ctx, websocket.MessageText, []byte("ready")) != nil {
		return
	}
	go func() { session.Wait(); cancel() }()
	go t.watch(ctx, cancel)
	for {
		typ, b, e := ws.Read(ctx)
		if e != nil {
			return
		}
		if typ == websocket.MessageBinary {
			if _, e = stdin.Write(b); e != nil {
				return
			}
		} else {
			var dim struct{ Rows, Cols int }
			if json.Unmarshal(b, &dim) != nil || dim.Rows < 1 || dim.Rows > 500 || dim.Cols < 1 || dim.Cols > 1000 || session.WindowChange(dim.Rows, dim.Cols) != nil {
				return
			}
		}
	}
}

var dialTarget = (&net.Dialer{}).DialContext

func (t target) watch(ctx context.Context, cancel context.CancelFunc) {
	tick := time.NewTicker(5 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			c, stop := context.WithTimeout(ctx, 2*time.Second)
			var allowed bool
			e := db.QueryRow(c, `select exists(select from console_targets where order_id=$1 and owner_id=$2 and address=$3 and host_key=$4 and login=$5)`, t.order, t.owner, t.address, t.key, t.login).Scan(&allowed)
			stop()
			if e != nil || !allowed {
				cancel()
				return
			}
		}
	}
}

type termOutput struct {
	ctx context.Context
	ws  *websocket.Conn
}

func (w termOutput) Write(b []byte) (int, error) {
	if e := w.ws.Write(w.ctx, websocket.MessageBinary, b); e != nil {
		return 0, e
	}
	return len(b), nil
}
