package main

import (
	"net/http"
	"strings"
)

// A test payment must never trigger a real provider transfer or licence.
func delivery(r *http.Request, u user, issue bool) (any, error) {
	var x struct{ Order, Code string }
	if read(r, &x) != nil || len(x.Order) != 36 || issue && u.Role != "superadmin" {
		return nil, invalid
	}
	if issue && (!strings.HasPrefix(x.Code, "TEST-") || len(x.Code) < 9 || len(x.Code) > 256 || strings.ContainsAny(x.Code, " \t\r\n")) || !issue && x.Code != "" {
		return nil, invalid
	}
	ctx := r.Context()
	box, e := vault()
	if e != nil {
		return nil, e
	}
	tx, e := db.Begin(ctx)
	if e != nil {
		return nil, e
	}
	defer tx.Rollback(ctx)
	var owner, id, state string
	var data []byte
	e = tx.QueryRow(ctx, `select o.id,o.owner_id,j.state,j.delivery from orders o join provisioning_jobs j on j.order_id=o.id join subscriptions s on s.order_id=o.id
 where o.id=$1 and not o.live and o.status='paid' and o.kind='purchase' and o.category in ('Cloud','Digital','cPanel') and not s.revoked and s.expires>now()
 for update of o,s,j`, x.Order).Scan(&id, &owner, &state, &data)
	if e != nil {
		return nil, invalid
	}
	aad := []byte("sandbox-delivery/" + id + "/" + owner)
	var result any
	if issue {
		if state != "sandbox" || data != nil {
			return nil, invalid
		}
		state = "ready"
		data = box.Seal(nil, nil, []byte(x.Code), aad)
		if e = notify(ctx, tx, owner, "Kode sandbox siap dibuka di Pesanan: "+id); e != nil {
			return nil, e
		}
	} else {
		if owner != u.ID || state != "ready" {
			return nil, invalid
		}
		plain, e := box.Open(nil, nil, data, aad)
		if e != nil {
			return nil, invalid
		}
		state = "claimed"
		result = M{"code": string(plain)}
		data = nil
	}
	if _, e = tx.Exec(ctx, "update provisioning_jobs set state=$2,delivery=$3 where order_id=$1", id, state, data); e != nil {
		return nil, e
	}
	if e = audit(ctx, tx, u, "delivery."+state, M{"order": id}); e != nil {
		return nil, e
	}
	return result, nil
}
