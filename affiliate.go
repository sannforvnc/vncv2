package main

import (
	"context"
	"github.com/jackc/pgx/v5"
	"net/http"
)

func refer(ctx context.Context, tx pgx.Tx, id, code string) error {
	if !guid.MatchString(code) {
		return invalid
	}
	tag, e := tx.Exec(ctx, `update orders o set affiliate=a.id,reward=o.amount*r.rate/100,hold_days=r.hold_days
 from profiles a,commission_rules r where o.id=$1 and a.referral=$2 and a.id<>o.owner_id and a.level is not null
 and r.scope=(select scope from commission_rules where scope in ('all','category:'||o.category,'product:'||o.product)
 order by case when scope like 'product:%' then 0 when scope like 'category:%' then 1 else 2 end limit 1)
 and r.rate>0 and o.amount*r.rate/100>0 and o.amount-o.amount*r.rate/100>=o.cost`, id, code)
	if e != nil {
		return e
	}
	if tag.RowsAffected() != 1 {
		return invalid
	}
	return nil
}
func cancelCommission(ctx context.Context, tx pgx.Tx, id string) error {
	var state, owner string
	var amount int64
	e := tx.QueryRow(ctx, "select state,owner_id,amount from commissions where order_id=$1 for update", id).Scan(&state, &owner, &amount)
	if e == pgx.ErrNoRows {
		return nil
	}
	if e != nil {
		return e
	}
	if state == "paid" {
		var balance int64
		if e = tx.QueryRow(ctx, "select balance from wallets where owner_id=$1 for update", owner).Scan(&balance); e != nil {
			return e
		}
		debit := min(balance, amount)
		if debit > 0 {
			if e = post(ctx, tx, owner, id, "reversal", -debit); e != nil {
				return e
			}
		}
		if amount > debit {
			if _, e = tx.Exec(ctx, "insert into commission_debts values($1,$2,$3)", id, owner, amount-debit); e != nil {
				return e
			}
		}
	}
	_, e = tx.Exec(ctx, "update commissions set state='cancelled' where order_id=$1", id)
	return e
}
func affiliate(r *http.Request, u user) (any, error) {
	ctx := r.Context()
	switch r.Method + " " + r.URL.Path {
	case "GET /api/affiliate":
		return rows(ctx, `select c.amount,c.state,c.created,c.available,o.title,o.amount as sale
 from commissions c join orders o on c.order_id=o.id where c.owner_id=$1 order by c.created desc`, u.ID)
	case "GET /api/admin/commissions":
		return rows(ctx, "select * from commissions order by created desc")
	case "GET /api/admin/rates":
		return rows(ctx, "select * from commission_rules order by scope")
	}
	if !u.admin() || r.Method != "POST" {
		return nil, invalid
	}
	var x struct {
		Scope, Order, Action string
		Rate, Hold           int
		Minimum              int64
	}
	if read(r, &x) != nil {
		return nil, invalid
	}
	tx, e := db.Begin(ctx)
	if e != nil {
		return nil, e
	}
	defer tx.Rollback(ctx)
	switch r.URL.Path {
	case "/api/admin/rates":
		if x.Rate < 0 || x.Rate > 100 || x.Hold < 0 || x.Hold > 365 || x.Minimum < 0 || x.Minimum > 100000000000 {
			return nil, invalid
		}
		tag, e := tx.Exec(ctx, `insert into commission_rules select $1::text,$2,$3,$4
 where $1='all' or exists(select from products where $1='category:'||category or $1='product:'||id)
 on conflict(scope) do update set rate=excluded.rate,hold_days=excluded.hold_days,minimum=excluded.minimum`, x.Scope, x.Rate, x.Hold, x.Minimum)
		if e != nil || tag.RowsAffected() != 1 {
			return nil, invalid
		}
	case "/api/admin/commissions":
		if !guid.MatchString(x.Order) {
			return nil, invalid
		}
		var owner, state string
		var amount int64
		if e = tx.QueryRow(ctx, "select id from orders where id=$1 and status='paid' and not live for update", x.Order).Scan(new(string)); e != nil {
			return nil, invalid
		}
		e = tx.QueryRow(ctx, `select owner_id,state,amount from commissions where order_id=$1 and available<=now() for update`, x.Order).Scan(&owner, &state, &amount)
		if e != nil {
			return nil, invalid
		}
		switch x.Action {
		case "approve":
			if state != "pending" {
				return nil, invalid
			}
			state = "approved"
		case "pay":
			if state != "approved" {
				return nil, invalid
			}
			var minPay int64
			if e = tx.QueryRow(ctx, `select minimum from commission_rules r,orders o where o.id=$1 and scope in ('all','category:'||o.category,'product:'||o.product)
 order by case when scope like 'product:%' then 0 when scope like 'category:%' then 1 else 2 end limit 1`, x.Order).Scan(&minPay); e != nil {
				return nil, e
			}
			if amount < minPay {
				return nil, invalid
			}
			// Credit gross reward, then apply outstanding reversed commissions.
			if e = post(ctx, tx, owner, x.Order, "commission", amount); e != nil {
				return nil, e
			}
			var remaining = amount
			for remaining > 0 {
				var debt string
				var due int64
				e = tx.QueryRow(ctx, "select order_id,amount from commission_debts where owner_id=$1 and amount>0 order by order_id limit 1 for update", owner).Scan(&debt, &due)
				if e == pgx.ErrNoRows {
					break
				}
				if e != nil {
					return nil, e
				}
				delta := min(due, remaining)
				if _, e = tx.Exec(ctx, "update commission_debts set amount=amount-$1 where order_id=$2", delta, debt); e != nil {
					return nil, e
				}
				remaining -= delta
			}
			if remaining < amount {
				if e = post(ctx, tx, owner, x.Order, "offset", remaining-amount); e != nil {
					return nil, e
				}
			}
			state = "paid"
		default:
			return nil, invalid
		}
		if _, e = tx.Exec(ctx, "update commissions set state=$1 where order_id=$2", state, x.Order); e != nil {
			return nil, e
		}
	default:
		return nil, invalid
	}
	return nil, audit(ctx, tx, u, r.URL.Path, x)
}
