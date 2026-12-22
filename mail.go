package main

import (
	"context"
	"encoding/json"
	"github.com/jackc/pgx/v5"
	"log/slog"
	"net/http"
	"net/mail"
	"strings"
	"time"
)

func stageEmail(ctx context.Context, u user, c config) error {
	from, e := mail.ParseAddress(c.Sender)
	if e != nil || from.Address != c.Sender || strings.ContainsAny(c.Sender, "\r\n") || u.Email == "" {
		return invalid
	}
	box, e := vault()
	if e != nil {
		return e
	}
	tx, e := db.Begin(ctx)
	if e != nil {
		return e
	}
	defer tx.Rollback(ctx)
	// One pending rotation per installation, including delayed retries.
	if _, e = tx.Exec(ctx, "select pg_advisory_xact_lock(380023)"); e != nil {
		return e
	}
	var id int64
	e = tx.QueryRow(ctx, `insert into email_queue(owner_id,body)
 select $1,'ZetaCloud: uji konfigurasi SMTP2GO.' where not exists(select from email_queue where candidate is not null and state in ('queued','sending')) returning id`, u.ID).Scan(&id)
	if e == pgx.ErrNoRows {
		return invalid
	}
	if e != nil {
		return e
	}
	raw, e := json.Marshal(c)
	if e != nil {
		return e
	}
	_, e = tx.Exec(ctx, "update email_queue set testing=true,candidate=$1 where id=$2", box.Seal(nil, nil, raw, []byte("smtp-test:"+u.ID)), id)
	if e != nil {
		return e
	}
	return audit(ctx, tx, u, "SMTP2GO test queued", M{"job": id})
}
func sendMail(ctx context.Context, c config, to, body string) (bool, bool) {
	var res struct {
		Data struct{ Succeeded, Failed int }
	}
	payload := M{"sender": "ZetaCloud <" + c.Sender + ">", "to": []string{to}, "subject": "ZetaCloud · Notifikasi", "text_body": body, "fastaccept": false}
	err := request(ctx, "https://api.smtp2go.com/v3/email/send", c.Key, "", payload, &res)
	if err != nil {
		return false, false
	}
	return res.Data.Succeeded == 1 && res.Data.Failed == 0, res.Data.Succeeded == 0 && res.Data.Failed == 1
}

// Persist the send intent before contacting SMTP2GO. A lost response or a
// crash needs operator review; only explicit rejection is safe to retry.
func processEmail(ctx context.Context) error {
	tx, e := db.Begin(ctx)
	if e != nil {
		return e
	}
	defer tx.Rollback(ctx)
	if _, e = tx.Exec(ctx, "update email_queue set state='uncertain',candidate=null where state='sending' and next_run<=now()"); e != nil {
		return e
	}
	var id int64
	var owner, to, body string
	var candidate []byte
	e = tx.QueryRow(ctx, `select q.id,q.owner_id,coalesce(p.contact,''),q.body,q.candidate from email_queue q join profiles p on q.owner_id=p.id
 where q.state='queued' and (q.testing or (select not paused from integration_controls where service='SMTP2GO')) and q.next_run<=now() order by q.next_run,q.id limit 1 for update of q skip locked`).Scan(&id, &owner, &to, &body, &candidate)
	if e == pgx.ErrNoRows {
		return tx.Commit(ctx)
	}
	if e != nil {
		return e
	}
	var c config
	if candidate != nil {
		box, err := vault()
		if err != nil {
			return err
		}
		raw, err := box.Open(nil, nil, candidate, []byte("smtp-test:"+owner))
		if err != nil {
			return err
		}
		if e = json.Unmarshal(raw, &c); e != nil {
			return e
		}
	} else {
		c, e = current(ctx, "SMTP2GO")
		if e != nil {
			return e
		}
	}
	if _, e = tx.Exec(ctx, "update email_queue set state='sending',next_run=now()+interval '2 minutes' where id=$1", id); e != nil {
		return e
	}
	if e = tx.Commit(ctx); e != nil {
		return e
	}
	accepted, rejected := sendMail(ctx, c, to, body)
	tx, e = db.Begin(ctx)
	if e != nil {
		return e
	}
	defer tx.Rollback(ctx)
	if e = tx.QueryRow(ctx, "select id from email_queue where id=$1 and state='sending' for update", id).Scan(&id); e != nil {
		return e
	}
	if accepted && candidate != nil {
		if e = saveConfig(ctx, tx, c, M{}); e != nil {
			return e
		}
		if _, e = tx.Exec(ctx, "insert into audit_logs(actor,action) values($1,'SMTP2GO API accepted test')", owner); e != nil {
			return e
		}
	}
	_, e = tx.Exec(ctx, `update email_queue set attempts=attempts+1,
 state=case when $2 then 'accepted' when not $3 then 'uncertain' when attempts>=4 then 'dead' else 'queued' end,
 next_run=now()+interval '1 minute'*(1<<attempts),candidate=case when $2 or not $3 or attempts>=4 then null else candidate end where id=$1`, id, accepted, rejected)
	if e != nil {
		return e
	}
	if _, e = tx.Exec(ctx, "insert into email_logs(job,accepted) values($1,$2)", id, accepted); e != nil {
		return e
	}
	return tx.Commit(ctx)
}
func mailWorker(ctx context.Context) {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			err := processEmail(ctx)
			pulse(ctx, "email", err == nil)
			if err != nil {
				slog.Error("email queue processing failed")
			}
		}
	}
}
func emailAdmin(r *http.Request, u user) (any, error) {
	if u.Role != "superadmin" {
		return nil, invalid
	}
	ctx := r.Context()
	if r.Method == "GET" {
		return rows(ctx, "select id,state,attempts,created,next_run,testing from email_queue order by id desc limit 100")
	}
	var x struct{ ID int64 }
	if r.Method != "POST" || read(r, &x) != nil {
		return nil, invalid
	}
	tx, e := db.Begin(ctx)
	if e != nil {
		return nil, e
	}
	defer tx.Rollback(ctx)
	tag, e := tx.Exec(ctx, "update email_queue set state='queued',attempts=0,next_run=now() where id=$1 and state='dead' and not testing", x.ID)
	if e != nil {
		return nil, e
	}
	if tag.RowsAffected() != 1 {
		return nil, invalid
	}
	return nil, audit(ctx, tx, u, "Retry email", x)
}
