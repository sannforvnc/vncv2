package main

import (
	"net/http"
	"sort"
	"time"
)

func prices(r *http.Request, u user) (any, error) {
	ctx := r.Context()
	if !u.admin() {
		return nil, invalid
	}
	if r.Method == "GET" {
		switch r.URL.Path {
		case "/api/admin/history":
			return rows(ctx, "select h.*,p.title,p.version from price_history h join products p on p.id=h.product order by h.id desc limit 200")
		case "/api/admin/rules":
			return rows(ctx, "select r.*,p.title from price_rules r join products p on p.id=r.product order by r.id desc")
		}
	}
	if r.Method != "POST" {
		return nil, invalid
	}
	tx, e := db.Begin(ctx)
	if e != nil {
		return nil, e
	}
	defer tx.Rollback(ctx)
	var detail any
	switch r.URL.Path {
	case "/api/admin/prices":
		var x struct {
			Changes []struct {
				ID, Version int
				Price       int64
			}
		}
		if read(r, &x) != nil || len(x.Changes) < 1 || len(x.Changes) > 500 {
			return nil, invalid
		}
		sort.Slice(x.Changes, func(i, j int) bool { return x.Changes[i].ID < x.Changes[j].ID })
		prev := 0
		for _, p := range x.Changes {
			if p.ID <= prev || p.Price < 1 || p.Price > 100000000000 {
				return nil, invalid
			}
			prev = p.ID
			tag, e := tx.Exec(ctx, "update products set price=$1,version=version+1 where id=$2 and version=$3 and $1>=coalesce(floor_price,cost,0)", p.Price, p.ID, p.Version)
			if e != nil {
				return nil, e
			}
			if tag.RowsAffected() != 1 {
				return nil, invalid
			}
		}
		detail = x
	case "/api/admin/rules":
		var x struct {
			ID, Product, Threshold int
			Kind, Customer         string
			Starts, Ends           time.Time
			Amount                 int64
		}
		if read(r, &x) != nil {
			return nil, invalid
		}
		if x.ID > 0 {
			tag, e := tx.Exec(ctx, "update price_rules set enabled=false where id=$1 and enabled", x.ID)
			if e != nil || tag.RowsAffected() != 1 {
				return nil, invalid
			}
		} else {
			if !x.Ends.After(x.Starts) || !x.Ends.After(time.Now()) || x.Amount < 1 || x.Amount > 100000000000 {
				return nil, invalid
			}
			e = tx.QueryRow(ctx, `insert into price_rules(product,kind,amount,customer,threshold,starts,ends)
 select id,$2,$3,nullif($4,'')::uuid,$5,$6,$7 from products where id=$1 and $3>=coalesce(floor_price,cost,0) and $3<=price returning id`,
				x.Product, x.Kind, x.Amount, x.Customer, x.Threshold, x.Starts, x.Ends).Scan(&x.ID)
			if e != nil {
				return nil, invalid
			}
		}
		detail = x
	default:
		return nil, invalid
	}
	return nil, audit(ctx, tx, u, r.URL.Path, detail)
}
