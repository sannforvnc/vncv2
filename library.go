package main

import (
	"context"
	"github.com/jackc/pgx/v5"
	"io"
	"net/http"
	"path"
	"strconv"
	"strings"
)

type gameChecks struct {
	inspect func(context.Context, gamePackage) (gamePackage, error)
	av      func(context.Context, []byte) error
	test    func(context.Context, []byte) error
}

var checks = gameChecks{inspectArchive, antivirus, sandboxGame}

func library(r *http.Request, u user) (any, error) {
	ctx := r.Context()
	if u.Role != "superadmin" {
		return nil, invalid
	}
	if r.Method == "GET" {
		data, err := rows(ctx, `select g.*,v.id,v.game,v.version,v.uploader,v.created,v.state,c.result,c.passed,f.filename,f.bytes,f.sha256,p.endpoints,p.kib,t.compatibility,t.customer,t.product,t.level,
 (select jsonb_agg(jsonb_build_object('action',action,'note',note,'actor',actor)) from j2me_game_approvals where version=v.id) reviews,
 (select jsonb_agg(n) from (select created,result,bytes from j2me_network_events where version=v.id order by id desc limit 10)n) events
 from j2me_game_versions v join j2me_games g on g.id=v.game join j2me_game_templates t on t.version=v.id join j2me_network_profiles p on p.version=v.id left join j2me_game_scans c on c.version=v.id left join j2me_game_files f on f.version=v.id and f.kind='source' where not g.archived order by v.created desc`)
		if err != nil {
			return nil, err
		}
		listeners, active := map[string]int{}, map[string]int{}
		bridges.Range(func(_, value any) bool {
			b := value.(*bridgeStatus)
			listeners[b.version]++
			if b.active.Load() {
				active[b.version]++
			}
			return true
		})
		for _, row := range data.([]M) {
			id := row["id"].(string)
			row["listeners"], row["active"] = listeners[id], active[id]
		}
		return data, nil
	}
	if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
		return uploadOfficial(r, u)
	}
	var x struct{ ID, Action, Note, Title, Description, Instructions, Cover, Category string }
	if read(r, &x) != nil || len(x.ID) != 36 || len(x.Note) > 500 {
		return nil, invalid
	}
	tx, e := db.Begin(ctx)
	if e != nil {
		return nil, e
	}
	defer tx.Rollback(ctx)
	var state, game string
	var passed bool
	if tx.QueryRow(ctx, `select state,game,exists(select from j2me_game_scans where version=v.id and passed) from j2me_game_versions v where id=$1 for update`, x.ID).Scan(&state, &game, &passed) != nil {
		return nil, invalid
	}
	next := ""
	switch x.Action {
	case "approve":
		if state == "SCANNING" && passed && strings.TrimSpace(x.Note) != "" {
			next = "APPROVED"
		}
	case "publish":
		if state == "APPROVED" && passed {
			next = "PUBLISHED"
		}
	case "disable":
		if state == "PUBLISHED" {
			next = "DISABLED"
		}
	case "reject":
		if state != "PUBLISHED" {
			next = "REJECTED"
		}
	case "edit":
		if strings.TrimSpace(x.Title) == "" || len(x.Title) > 100 || !coverOK(x.Cover) {
			return nil, invalid
		}
		_, e = tx.Exec(ctx, "update j2me_games set title=$1,description=$2,instructions=$3,cover=$4,category=$5 where id=$6", x.Title, x.Description, x.Instructions, x.Cover, x.Category, game)
		next = state
	case "archive":
		var id string
		e = tx.QueryRow(ctx, `update j2me_games set archived=true where id=$1 and not exists(select from j2me_game_versions v left join emulator_sessions m on m.game=v.id where v.game=$1 and (m.game is not null or v.state='PUBLISHED')) returning id`, game).Scan(&id)
		if e != nil {
			return nil, invalid
		}
		next = state
	}
	if e != nil || next == "" {
		return nil, invalid
	}
	if _, e = tx.Exec(ctx, "update j2me_game_versions set state=$1 where id=$2", next, x.ID); e != nil {
		return nil, e
	}
	if _, e = tx.Exec(ctx, "insert into j2me_game_approvals(version,actor,action,note) values($1,$2,$3,$4)", x.ID, u.ID, x.Action, x.Note); e != nil {
		return nil, e
	}
	if e = audit(ctx, tx, u, "library."+x.Action, x); e != nil {
		return nil, e
	}
	if next == "DISABLED" {
		return nil, terminateGame(ctx, x.ID)
	}
	return nil, nil
}
func coverOK(s string) bool { return s == "" || strings.HasPrefix(s, "https://") && len(s) <= 500 }

func terminateGame(ctx context.Context, v string) error {
	for {
		tx, e := db.Begin(ctx)
		if e != nil {
			return e
		}
		var id string
		e = tx.QueryRow(ctx, "select order_id from emulator_sessions where game=$1 limit 1 for update", v).Scan(&id)
		if e == pgx.ErrNoRows {
			tx.Rollback(ctx)
			return nil
		}
		if e != nil || stopContainer("zeta-session-"+id) != nil {
			tx.Rollback(ctx)
			return invalid
		}
		if _, e = tx.Exec(ctx, "delete from emulator_sessions where order_id=$1", id); e != nil {
			tx.Rollback(ctx)
			return e
		}
		if e = tx.Commit(ctx); e != nil {
			return e
		}
	}
}

func uploadOfficial(r *http.Request, u user) (any, error) {
	ctx := r.Context()
	if r.ParseMultipartForm(5<<20) != nil {
		return nil, invalid
	}
	defer r.MultipartForm.RemoveAll()
	get := func(k string) string { return strings.TrimSpace(r.PostFormValue(k)) }
	title, ver := get("title"), get("version")
	if title == "" || len(title) > 100 || ver == "" || len(ver) > 50 || !coverOK(get("cover")) {
		return nil, invalid
	}
	endpoints := strings.Fields(get("endpoints"))
	if len(endpoints) > 8 {
		return nil, invalid
	}
	for _, target := range endpoints {
		if !permitted(target) {
			return nil, invalid
		}
	}
	kib, _ := strconv.Atoi(get("kib"))
	if kib == 0 {
		kib = 64
	}
	if kib < 8 || kib > 512 {
		return nil, invalid
	}
	p := gamePackage{Version: ver}
	bad := false
	for k, headers := range r.MultipartForm.File {
		if len(headers) != 1 || k != "jar" && k != "jad" {
			return nil, invalid
		}
		h := headers[0]
		if h.Size == 0 || h.Size > 4<<20 || k == "jad" && h.Size > 65536 {
			return nil, invalid
		}
		f, e := h.Open()
		if e != nil {
			return nil, invalid
		}
		b, e := io.ReadAll(f)
		f.Close()
		if e != nil {
			return nil, invalid
		}
		mime := strings.Split(h.Header.Get("Content-Type"), ";")[0]
		if k == "jar" {
			p.Jar = b
			p.Name = h.Filename
			ext := strings.ToLower(path.Ext(p.Name))
			if ext != ".zip" && ext != ".jar" || mime != "application/octet-stream" && mime != "application/java-archive" && mime != "application/zip" && mime != "application/x-java-archive" || http.DetectContentType(b) != "application/zip" {
				bad = true
			}
		} else {
			p.Jad = b
			if !strings.HasSuffix(strings.ToLower(h.Filename), ".jad") || mime != "text/plain" && mime != "application/octet-stream" && mime != "text/vnd.sun.j2me.app-descriptor" {
				bad = true
			}
		}
	}
	if p.Jar == nil {
		return nil, invalid
	}
	tx, e := db.Begin(ctx)
	if e != nil {
		return nil, e
	}
	defer tx.Rollback(ctx)
	game := get("game")
	if game == "" {
		e = tx.QueryRow(ctx, "insert into j2me_games(title,description,category,instructions,cover) values($1,$2,$3,$4,$5) returning id", title, get("description"), get("category"), get("instructions"), get("cover")).Scan(&game)
	} else {
		e = tx.QueryRow(ctx, "select id from j2me_games where id=$1 and not archived for update", game).Scan(&game)
	}
	if e != nil {
		return nil, invalid
	}
	var id string
	if tx.QueryRow(ctx, "insert into j2me_game_versions(game,version,uploader,state) values($1,$2,$3,'UPLOADED') returning id", game, ver, u.ID).Scan(&id) != nil {
		return nil, invalid
	}
	if _, e = tx.Exec(ctx, `insert into j2me_game_templates(version,product,customer,level,compatibility) values($1,nullif($2,'')::int,nullif($3,'')::uuid,nullif($4,''),$5)`, id, get("product"), get("customer"), get("level"), get("compatibility")); e != nil {
		return nil, invalid
	}
	if _, e = tx.Exec(ctx, "insert into j2me_network_profiles values($1,$2,$3)", id, endpoints, kib); e != nil {
		return nil, e
	}
	save := func(kind, name string, b []byte) error {
		key := id + "/" + kind
		if _, e := storage(ctx, "/object/j2me/"+key, b); e != nil {
			return e
		}
		_, e := tx.Exec(ctx, "insert into j2me_game_files values($1,$2,$3,$4,$5,$6)", id, kind, name, len(b), hashGame(b), key)
		return e
	}
	if e = save("source", p.Name, p.Jar); e != nil {
		return nil, invalid
	}
	state, result, passed := "QUARANTINED", "Paket tidak valid atau pemeriksa tidak tersedia", false
	if !bad {
		out, err := checks.inspect(ctx, p)
		if err == nil {
			state, result = "SCAN_FAILED", "Antivirus gagal atau mendeteksi ancaman"
			for _, file := range [][]byte{p.Jar, out.Jar, out.Jad} {
				if len(file) > 0 {
					err = checks.av(ctx, file)
					if err != nil {
						break
					}
				}
			}
			if err == threat {
				state, result = "QUARANTINED", "Ancaman terdeteksi"
			}
			if err == nil {
				result = "Uji startup sandbox gagal"
				if checks.test(ctx, out.Jar) == nil {
					if e = save("jar", out.Name, out.Jar); e != nil {
						return nil, e
					}
					if len(out.Jad) > 0 {
						if e = save("jad", "descriptor.jad", out.Jad); e != nil {
							return nil, e
						}
					}
					state, result, passed = "SCANNING", "Struktur, antivirus dan startup lulus; menunggu tinjauan", true
				}
			}
		}
	}
	if _, e = tx.Exec(ctx, "insert into j2me_game_scans(version,result,passed) values($1,$2,$3)", id, result, passed); e != nil {
		return nil, e
	}
	if _, e = tx.Exec(ctx, "update j2me_game_versions set state=$1 where id=$2", state, id); e != nil {
		return nil, e
	}
	info := M{"id": id, "state": state, "result": result, "endpoints": endpoints}
	return info, audit(ctx, tx, u, "library.upload", info)
}
