begin;
set local search_path=zeta,public;
alter table orders add column check_after timestamptz not null default now()+interval '2 minutes';
create index on orders(check_after) where not live and status='pending' and payment_id is not null;
alter table provider_accounts add column check_after timestamptz not null default now()+interval '5 minutes';
create table worker_health(worker text primary key,heartbeat timestamptz not null,healthy boolean not null);
alter table worker_health enable row level security;
commit;
