package main

import "net/http"

type costReview struct {
	Order, Status                              string
	Version                                    int
	Gateway, Operations, Tax, Extra, Recovered *int64
}

func costs(r *http.Request, u user) (any, error) {
	ctx := r.Context()
	if r.Method == "GET" {
		return rows(ctx, `select *,round(100.0*net/nullif(revenue,0),2)::float8 margin from profit_report order by created desc,id`)
	}
	var c costReview
	if r.Method != "POST" || u.Role != "superadmin" || read(r, &c) != nil || len(c.Order) != 36 || c.Version < 0 {
		return nil, invalid
	}
	for _, x := range []*int64{c.Gateway, c.Operations, c.Tax, c.Extra, c.Recovered} {
		if x == nil || *x < 0 || *x > 100000000000 {
			return nil, invalid
		}
	}
	tx, e := db.Begin(ctx)
	if e != nil {
		return nil, e
	}
	defer tx.Rollback(ctx)
	var cost int64
	e = tx.QueryRow(ctx, `select cost from orders where id=$1 and not live and kind<>'topup' and status=$2 and status in ('paid','refunded') for update`, c.Order, c.Status).Scan(&cost)
	if e != nil || *c.Recovered > cost || (*c.Recovered > 0 && c.Status != "refunded") {
		return nil, invalid
	}
	tag, e := tx.Exec(ctx, `insert into cost_reviews(order_id,actor,gateway,operations,tax,extra,recovered,status)
 select $1,$2,$3,$4,$5,$6,$7,$8 where $9::int=0 or exists(select from cost_reviews where order_id=$1 and version=$9)
 on conflict(order_id) do update set actor=$2,gateway=$3,operations=$4,tax=$5,extra=$6,recovered=$7,status=$8,version=cost_reviews.version+1,updated=now() where cost_reviews.version=$9`, c.Order, u.ID, c.Gateway, c.Operations, c.Tax, c.Extra, c.Recovered, c.Status, c.Version)
	if e != nil {
		return nil, e
	}
	if tag.RowsAffected() != 1 {
		return nil, invalid
	}
	return nil, audit(ctx, tx, u, "costs", c)
}
