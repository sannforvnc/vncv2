begin;
set local search_path=zeta,public;
create table cost_reviews(
 order_id uuid primary key references orders,
 actor uuid not null references profiles,
 gateway bigint not null check(gateway between 0 and 100000000000),
 operations bigint not null check(operations between 0 and 100000000000),
 tax bigint not null check(tax between 0 and 100000000000),
 extra bigint not null check(extra between 0 and 100000000000),
 recovered bigint not null check(recovered between 0 and 100000000000),
 status text not null check(status in ('paid','refunded')),
 version int not null default 1,
 updated timestamptz not null default now()
);
alter table cost_reviews enable row level security;

-- Require explicit cost confirmation even for legacy fee=0 records.
create view profit_report with (security_invoker=true) as
with ledger as (
 select o.id,o.product,o.title,o.category,o.created,o.kind,o.status,o.amount,
 case when o.status='refunded' then o.amount else 0 end refund,
 o.cost,case when o.status='paid' then o.reward else 0 end commission,
 o.fee reported_fee,c.gateway,c.operations,c.tax,c.extra,c.recovered,
 coalesce(c.version,0) version,c.status=o.status reviewed
 from orders o left join cost_reviews c on c.order_id=o.id
 where not o.live and o.kind<>'topup' and o.status in ('paid','refunded')
), totals as (
 select *, amount-refund revenue,
 case when reviewed then amount-refund-cost+recovered end gross
 from ledger
)
select *,gross-gateway-operations-tax-extra-commission net from totals;
commit;
