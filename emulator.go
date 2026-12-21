package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"

	"io"

	"log/slog"
	"net/http"
	"os"
	"os/exec"

	"time"

	"github.com/coder/websocket"
	"github.com/jackc/pgx/v5"
)

const emulatorImage = "zetacloud-freej2me:1"

var emulatorEnabled = os.Getenv("ZETA_EMULATOR_ENABLED") == "1"

func docker(ctx context.Context, in []byte, args ...string) error {
	ctx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "docker", args...)
	cmd.Stdin = bytes.NewReader(in)
	if cmd.Run() != nil {
		return invalid
	}
	return nil
}
func stopContainer(name string) error {
	stopBridge(name)
	// Always bounded even if the originating HTTP request is cancelled.
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "docker", "rm", "-f", name)
	out, e := cmd.CombinedOutput()
	if e != nil && !bytes.Contains(out, []byte("No such container")) {
		return invalid
	}
	return nil
}
func startContainer(ctx context.Context, name, game string, jar []byte, endpoints []string, kib int, id, version string) error {
	if e := stopContainer(name); e != nil {
		return e
	}
	args := append([]string{"run", "-d", "--name", name}, containerLimits()...)
	args = append(args, "--log-driver", "none", "-v", "zeta-rms-"+game+":/rms", emulatorImage)
	if docker(ctx, nil, args...) != nil {
		return invalid
	}
	if len(endpoints) > 0 {
		startBridge(name, id, version, endpoints, kib)
	}
	if docker(ctx, jar, "exec", "-i", name, "sh", "-c", "cat >/tmp/incoming && mv /tmp/incoming /tmp/game.jar") != nil {
		return invalid
	}
	return docker(ctx, nil, "exec", name, "sh", "-c", "for n in $(seq 1 50); do socat -T1 - TCP:127.0.0.1:5900 </dev/null && exit 0; sleep .1; done; exit 1")
}
func play(w http.ResponseWriter, r *http.Request, u user) error {
	var x struct{ Order, Game, Action string }
	if !emulatorEnabled || read(r, &x) != nil {
		return invalid
	}
	ctx := r.Context()
	tx, e := db.Begin(ctx)
	if e != nil {
		return e
	}
	defer tx.Rollback(ctx)
	var id string
	e = tx.QueryRow(ctx, `select o.id from orders o join subscriptions s on o.id=s.order_id where o.id=$1 and o.owner_id=$2 and o.status='paid' and not o.live and o.category='J2ME' and s.expires>now() and not s.revoked for update of o,s`, x.Order, u.ID).Scan(&id)
	if e != nil {
		return invalid
	}
	name := "zeta-session-" + id
	if x.Action == "stop" {
		if e = stopContainer(name); e != nil {
			return e
		}
		if _, e = tx.Exec(ctx, "delete from emulator_sessions where order_id=$1", id); e != nil {
			return e
		}
		return audit(ctx, tx, u, "emulator stopped", M{"order": id})
	}
	if x.Action == "start" {
		var jar []byte
		var game string
		var key, digest string
		var endpoints []string
		var kib int
		if tx.QueryRow(ctx, `select a.id,a.object_key,a.sha256,a.endpoints,a.kib from j2me_allowed a join j2me_game_versions v on a.id=v.id where a.id=$1 and a.order_id=$2 and a.owner_id=$3 and v.state='PUBLISHED' for share of v`, x.Game, id, u.ID).Scan(&game, &key, &digest, &endpoints, &kib) != nil {
			return invalid
		}
		jar, e = fetchGame(ctx, key, digest)
		if e != nil {
			return e
		}
		if _, e = tx.Exec(ctx, "insert into j2me_instance_games(order_id,version) values($1,$2)", id, game); e != nil {
			return invalid
		}
		if _, e = tx.Exec(ctx, `insert into j2me_emulator_instances(order_id,owner_id,game) values($1,$2,$3) on conflict(order_id) do update set game=$3,started=now(),ticket=null,ticket_until=null`, id, u.ID, game); e != nil {
			return invalid
		}
		committed := false
		defer func() {
			if !committed && stopContainer(name) != nil {
				slog.Error("emulator cleanup failed")
			}
		}()
		if e = startContainer(ctx, name, id+"-"+game, jar, endpoints, kib, id, game); e != nil {
			return e
		}
		if e = audit(ctx, tx, u, "emulator started", M{"order": id, "game": game}); e != nil {
			return e
		}
		committed = true
		return nil
	}
	if x.Action != "connect" {
		return invalid
	}
	token := rand.Text()
	digest := sha256.Sum256([]byte(token))
	tag, e := tx.Exec(ctx, "update emulator_sessions set ticket=$1,ticket_until=now()+interval '20 seconds' where order_id=$2 and owner_id=$3 and exists(select from j2me_allowed a where a.order_id=$2 and a.id=emulator_sessions.game)", digest[:], id, u.ID)
	if e != nil || tag.RowsAffected() != 1 {
		return invalid
	}
	if e = tx.Commit(ctx); e != nil {
		return e
	}
	http.SetCookie(w, &http.Cookie{Name: "zeta_display", Value: token, Path: "/api/display", HttpOnly: true, SameSite: http.SameSiteStrictMode, Secure: r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https", MaxAge: 20})
	return nil
}
func display(w http.ResponseWriter, r *http.Request) {
	cookie, e := r.Cookie("zeta_display")
	if !emulatorEnabled || e != nil || r.Header.Get("Origin") == "" {
		http.Error(w, "Forbidden", 403)
		return
	}
	digest := sha256.Sum256([]byte(cookie.Value))
	var id string
	var expires time.Time
	e = db.QueryRow(r.Context(), `update emulator_sessions m set ticket=null from orders o,subscriptions s
 where m.ticket=$1 and m.ticket_until>now() and exists(select from j2me_allowed a where a.order_id=m.order_id and a.id=m.game) and m.order_id=o.id and m.owner_id=o.owner_id and s.order_id=o.id and o.status='paid' and not s.revoked and s.expires>now() returning o.id,s.expires`, digest[:]).Scan(&id, &expires)
	if e != nil {
		http.Error(w, "Forbidden", 403)
		return
	}
	ws, e := websocket.Accept(w, r, &websocket.AcceptOptions{Subprotocols: []string{"binary"}})
	if e != nil {
		return
	}
	defer ws.CloseNow()
	ctx, cancel := context.WithDeadline(r.Context(), expires)
	defer cancel()
	conn := websocket.NetConn(ctx, ws, websocket.MessageBinary)
	ws.SetReadLimit(1 << 20)
	defer conn.Close()
	cmd := exec.CommandContext(ctx, "docker", "exec", "-i", "zeta-session-"+id, "socat", "-", "TCP:127.0.0.1:5900")
	in, e := cmd.StdinPipe()
	if e != nil {
		return
	}
	out, e := cmd.StdoutPipe()
	if e != nil {
		return
	}
	if cmd.Start() != nil {
		return
	}
	done := make(chan struct{}, 2)
	go func() { io.Copy(in, conn); in.Close(); done <- struct{}{} }()
	go func() { io.Copy(conn, out); done <- struct{}{} }()
	select {
	case <-ctx.Done():
	case <-done:
	}
	cancel()
	ws.CloseNow()
	cmd.Wait()
}
func reap(ctx context.Context) error {
	tx, e := db.Begin(ctx)
	if e != nil {
		return e
	}
	defer tx.Rollback(ctx)
	var id string
	e = tx.QueryRow(ctx, `select m.order_id from emulator_sessions m join subscriptions s on s.order_id=m.order_id where not exists(select from j2me_allowed a where a.order_id=m.order_id and a.id=m.game) limit 1 for update of m skip locked`).Scan(&id)
	if e == pgx.ErrNoRows {
		return nil
	}
	if e != nil {
		return e
	}
	if e = stopContainer("zeta-session-" + id); e != nil {
		return e
	}
	if _, e = tx.Exec(ctx, "delete from emulator_sessions where order_id=$1", id); e != nil {
		return e
	}
	return tx.Commit(ctx)
}

func containerLimits() []string {
	return []string{"--network", "none", "--cap-drop", "ALL", "--security-opt", "no-new-privileges", "--user", "10001:10001", "--memory", "384m", "--memory-swap", "384m", "--cpus", "0.5", "--pids-limit", "96", "--read-only", "--tmpfs", "/tmp:rw,noexec,nosuid,size=32m,mode=1777"}
}
func runtimeReady(ctx context.Context) bool {
	args := append([]string{"run", "--rm", "--pull=never", "--tmpfs", "/rms:rw,noexec,nosuid,size=8m,uid=10001,gid=10001"}, containerLimits()...)
	args = append(args, "--entrypoint", "sh", emulatorImage, "-c", `test -r /opt/run.sh && test -w /rms && test "$(cat /sys/fs/cgroup/pids.max)" = 96 && test "$(cat /sys/fs/cgroup/memory.max)" = 402653184 && test "$(cat /sys/fs/cgroup/cpu.max)" = "50000 100000"`)
	return docker(ctx, nil, args...) == nil
}
