package main

import (
	"context"
	"github.com/jackc/pgx/v5"
	"log/slog"
	"time"
)

func pulse(ctx context.Context, name string, ok bool) {
	_, e := db.Exec(ctx, `insert into worker_health values($1,now(),$2)
 on conflict(worker) do update set heartbeat=now(),healthy=$2`, name, ok)
	if e != nil && ctx.Err() == nil {
		slog.Error("heartbeat failed", "worker", name)
	}
}
func syncDue(ctx context.Context) error {
	var service string
	e := db.QueryRow(ctx, `update provider_accounts set check_after=now()+interval '5 minutes'
 where service=(select service from provider_accounts where enabled and check_after<=now()
 order by check_after,priority limit 1 for update skip locked) returning service`).Scan(&service)
	if e == pgx.ErrNoRows {
		return nil
	}
	if e != nil {
		return e
	}
	return syncAccount(ctx, service)
}
func providerWorker(ctx context.Context) {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			e := syncDue(ctx)
			pulse(ctx, "provider", e == nil)
			if e != nil {
				slog.Error("inventory sync failed")
			}
		}
	}
}
func monitor(ctx context.Context) (any, error) {
	start := time.Now()
	if e := db.Ping(ctx); e != nil {
		return nil, e
	}
	latency := time.Since(start).Microseconds()
	return rows(ctx, `select $1::bigint database_us,
 (select count(*) from profiles) profiles,
 (select count(*) from orders where status='pending') pending,
 (select count(*) from orders where status in ('review','unconfirmed')) review,
 (select count(*) from email_queue where state='dead') dead,
 (select count(*) from provider_accounts where failure is not null) failures,
 (select max(created) from payment_events where id not like 'poll:%') webhook,
 (select jsonb_agg(jsonb_build_object('worker',worker,'heartbeat',heartbeat,'ok',healthy and heartbeat>now()-interval '60 seconds')) from worker_health) workers`, latency)
}
