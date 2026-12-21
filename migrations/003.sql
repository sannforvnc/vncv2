begin;
set local search_path=zeta,public;
alter table orders alter column product drop not null,
 add column kind text not null default 'purchase' check(kind in ('purchase','topup','renewal')),
 add column days int check(days>0),
 add column parent uuid references orders,
 add constraint order_type check((kind='topup')=(product is null) and (kind='renewal')=(parent is not null));
create table wallets(owner_id uuid primary key references profiles,balance bigint not null default 0 check(balance>=0));
create table wallet_transactions(id bigserial primary key,owner_id uuid not null references wallets,order_id uuid not null references orders,kind text not null check(kind in ('topup','refund','renewal')),amount bigint not null check(amount<>0),created timestamptz not null default now(),unique(order_id,kind));
create index on wallet_transactions(owner_id,id);
create table invoices(number bigint generated always as identity primary key,order_id uuid not null unique references orders,issued timestamptz not null default now());
create table subscriptions(order_id uuid primary key references orders,expires timestamptz not null,revoked boolean not null default false);
create table notifications(id bigserial primary key,owner_id uuid not null references profiles,body text not null,created timestamptz not null default now());
create index on notifications(owner_id,id);
create index on support_tickets(owner_id,id);
create table provider_accounts(service text primary key,version int not null,enabled boolean not null default true,priority int not null default 100 check(priority between 0 and 10000),inventory jsonb not null,synced timestamptz not null default now(),failure text,foreign key(service,version) references settings);
alter table wallets enable row level security;
alter table wallet_transactions enable row level security;
alter table subscriptions enable row level security;
alter table invoices enable row level security;
alter table notifications enable row level security;
alter table provider_accounts enable row level security;
commit;
