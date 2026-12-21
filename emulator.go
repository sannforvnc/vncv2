package main

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"

	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"os/exec"
	"strings"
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
func validGame(jar []byte) bool {
	z, e := zip.NewReader(bytes.NewReader(jar), int64(len(jar)))
	if e != nil || len(z.File) > 2000 {
		return false
	}
	var total uint64
	manifest, classes := false, false
	seen := map[string]bool{}
	for _, f := range z.File {
		if !fs.ValidPath(strings.TrimSuffix(f.Name, "/")) || strings.Contains(f.Name, "\\") || seen[f.Name] || f.UncompressedSize64 > 16<<20 || !f.Mode().IsRegular() && !f.FileInfo().IsDir() {
			return false
		}
		seen[f.Name] = true
		total += f.UncompressedSize64
		if total > 32<<20 {
			return false
		}
		if strings.HasSuffix(f.Name, ".class") {
			classes = true
		}
		if f.Name == "META-INF/MANIFEST.MF" {
			if f.UncompressedSize64 > 65536 {
				return false
			}
			r, e := f.Open()
			if e != nil {
				return false
			}
			b, e := io.ReadAll(io.LimitReader(r, 65537))
			r.Close()
			manifest = e == nil && bytes.Contains(b, []byte("MIDlet-1:"))
		}
	}
	return manifest && classes
}
func upload(r *http.Request, u user) error {
	if r.ParseMultipartForm(5<<20) != nil {
		return invalid
	}
	defer r.MultipartForm.RemoveAll()
	file, header, e := r.FormFile("jar")
	if e != nil {
		return invalid
	}
	defer file.Close()
	title := strings.TrimSpace(r.FormValue("title"))
	if len(title) == 0 || len(title) > 100 || !strings.HasSuffix(strings.ToLower(header.Filename), ".jar") || header.Size > 4<<20 {
		return invalid
	}
	jar, e := io.ReadAll(file)
	if e != nil || !validGame(jar) {
		return invalid
	}
	var jad string
	if f, h, e := r.FormFile("jad"); e == nil {
		defer f.Close()
		if !strings.HasSuffix(strings.ToLower(h.Filename), ".jad") || h.Size > 65536 {
			return invalid
		}
		b, e := io.ReadAll(f)
		if e != nil || !bytes.Contains(b, []byte("MIDlet-Name:")) {
			return invalid
		}
		jad = string(b)
	}
	ctx := r.Context()
	tx, e := db.Begin(ctx)
	if e != nil {
		return e
	}
	defer tx.Rollback(ctx)
	if _, e = tx.Exec(ctx, "select id from profiles where id=$1 for update", u.ID); e != nil {
		return e
	}
	var id string
	e = tx.QueryRow(ctx, `insert into games(owner_id,title,jar,jad) select $1,$2,$3,$4
 where (select count(*) from games where owner_id=$1)<10 and exists(select from orders o join subscriptions s on o.id=s.order_id where o.owner_id=$1 and o.category='J2ME' and o.status='paid' and not s.revoked and s.expires>now()) returning id`, u.ID, title, jar, jad).Scan(&id)
	if e != nil {
		return invalid
	}
	return audit(ctx, tx, u, "game uploaded", M{"game": id})
}
func stopContainer(name string) error {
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
func startContainer(ctx context.Context, name, game string, jar []byte) error {
	if e := stopContainer(name); e != nil {
		return e
	}
	args := append([]string{"run", "-d", "--name", name}, containerLimits()...)
	args = append(args, "--log-driver", "none", "-v", "zeta-rms-"+game+":/rms", emulatorImage)
	if docker(ctx, nil, args...) != nil {
		return invalid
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
		if tx.QueryRow(ctx, "select id,jar from games where id=$1 and owner_id=$2", x.Game, u.ID).Scan(&game, &jar) != nil {
			return invalid
		}
		if _, e = tx.Exec(ctx, `insert into emulator_sessions(order_id,owner_id,game) values($1,$2,$3) on conflict(order_id) do update set game=$3,started=now(),ticket=null,ticket_until=null`, id, u.ID, game); e != nil {
			return invalid
		}
		committed := false
		defer func() {
			if !committed && stopContainer(name) != nil {
				slog.Error("emulator cleanup failed")
			}
		}()
		if e = startContainer(ctx, name, game, jar); e != nil {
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
	tag, e := tx.Exec(ctx, "update emulator_sessions set ticket=$1,ticket_until=now()+interval '20 seconds' where order_id=$2 and owner_id=$3", digest[:], id, u.ID)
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
 where m.ticket=$1 and m.ticket_until>now() and m.order_id=o.id and m.owner_id=o.owner_id and s.order_id=o.id and o.status='paid' and not s.revoked and s.expires>now() returning o.id,s.expires`, digest[:]).Scan(&id, &expires)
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
	e = tx.QueryRow(ctx, `select m.order_id from emulator_sessions m join subscriptions s on s.order_id=m.order_id where s.revoked or s.expires<=now() limit 1 for update of m skip locked`).Scan(&id)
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
	args := append([]string{"run", "--rm", "--pull=never"}, containerLimits()...)
	args = append(args, "--entrypoint", "sh", emulatorImage, "-c", `test -r /opt/run.sh && test -w /rms && test "$(cat /sys/fs/cgroup/pids.max)" = 96 && test "$(cat /sys/fs/cgroup/memory.max)" = 402653184 && test "$(cat /sys/fs/cgroup/cpu.max)" = "50000 100000"`)
	return docker(ctx, nil, args...) == nil
}
