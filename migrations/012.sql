begin;
set local search_path=zeta,public;
alter table provider_accounts add column allocation_limit int not null default 0 check(allocation_limit>=0),
 add column safety int not null default 0 check(safety>=0),
 add column region_filter text not null default '';
create table resource_reservations(
 id uuid primary key, service text not null references provider_accounts,
 version int not null, actor uuid not null references profiles,
 region text not null, plan text not null, image text not null,
 created timestamptz not null default now(), expires timestamptz not null,
 released timestamptz, check(expires>created),
 foreign key(service,version) references settings
);
alter table resource_reservations enable row level security;
create index on resource_reservations(service,expires) where released is null;
create view allocation_pool with (security_invoker=true) as
 select p.*,r.reserved,
 case when p.enabled and p.failure is null and p.synced>now()-interval '10 minutes'
 and p.service like 'DigitalOcean:%' and p.inventory->>'scope' is not null
 and not exists(select from provider_accounts a where a.service<>p.service and a.inventory->>'scope'=p.inventory->>'scope')
 then greatest(0,least(p.allocation_limit,(p.inventory->>'slots')::int-p.safety)-r.reserved)
 else 0 end available
 from provider_accounts p cross join lateral (
 select count(*) reserved from resource_reservations where service=p.service and released is null and expires>now()
 )r;
commit;
