package main

import (
	"context"
	"github.com/jackc/pgx/v5"
	"log/slog"
	"time"
)

func renewDue(ctx context.Context) error {
	tx, e := db.Begin(ctx)
	if e != nil {
		return e
	}
	defer tx.Rollback(ctx)
	var parent, owner, id string
	var price int64
	var days int
	var approved bool
	e = tx.QueryRow(ctx, `select o.id,o.owner_id,gen_random_uuid(),s.agreed_price,s.agreed_days,
 coalesce(p.status='published' and p.days=s.agreed_days and quote(p,o.owner_id)=s.agreed_price and p.floor_price<=s.agreed_price,false)
 from subscriptions s join orders o on o.id=s.order_id join products p on p.id=o.product
 where s.agreed_price is not null and not s.revoked and not o.live and o.status='paid'
 and s.expires>now() and s.expires<=now()+interval '2 hours'
 order by s.expires limit 1 for update of o,s skip locked for share of p`).Scan(&parent, &owner, &id, &price, &days, &approved)
	if e == pgx.ErrNoRows {
		return nil
	}
	if e != nil {
		return e
	}
	reason := "Ketentuan berubah"
	if approved {
		var balance int64
		e = tx.QueryRow(ctx, "select balance from wallets where owner_id=$1 for update", owner).Scan(&balance)
		if e != nil && e != pgx.ErrNoRows {
			return e
		}
		if balance >= price {
			if e = extend(ctx, tx, owner, parent, id, price, days); e != nil {
				return e
			}
			return audit(ctx, tx, user{ID: owner}, "automatic.renewed", M{"order": parent, "renewal": id})
		}
		reason = "Saldo uji tidak cukup"
	}
	if _, e = tx.Exec(ctx, "update subscriptions set agreed_price=null,agreed_days=null where order_id=$1", parent); e != nil {
		return e
	}
	if e = notify(ctx, tx, owner, reason+". Perpanjangan otomatis dinonaktifkan: "+parent); e != nil {
		return e
	}
	return audit(ctx, tx, user{ID: owner}, "automatic.paused", M{"order": parent, "reason": reason})
}
func renewalWorker(ctx context.Context) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			c, cancel := context.WithTimeout(ctx, 4*time.Second)
			e := renewDue(c)
			cancel()
			pulse(ctx, "renewal", e == nil)
			if e != nil {
				slog.Error("renewal worker failed")
			}
		}
	}
}
