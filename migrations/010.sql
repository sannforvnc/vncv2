begin;
set local search_path=zeta,public;
alter table profiles add column referral uuid not null unique default gen_random_uuid();
alter table orders add column affiliate uuid references profiles, add column reward bigint not null default 0 check(reward>=0),
 add column hold_days int not null default 0 check(hold_days>=0),add check(affiliate is null or affiliate<>owner_id);
create table commission_rules(
 scope text primary key,rate int not null check(rate between 0 and 100), hold_days int not null check(hold_days between 0 and 365),
 minimum bigint not null check(minimum between 0 and 100000000000));
insert into commission_rules values('all',0,7,0);
create table commissions(order_id uuid primary key references orders,owner_id uuid not null references profiles,
 amount bigint not null check(amount>0),state text not null default 'pending' check(state in ('pending','approved','paid','cancelled')),
 available timestamptz not null,created timestamptz not null default now());
create index on commissions(owner_id,state);
alter table commission_rules enable row level security;
alter table commissions enable row level security;
alter table wallet_transactions drop constraint wallet_transactions_kind_check;
alter table wallet_transactions add check(kind in ('topup','refund','renewal','commission','reversal','offset'));
create table commission_debts(order_id uuid primary key references commissions,owner_id uuid not null references profiles,amount bigint not null check(amount>=0));
alter table commission_debts enable row level security;
commit;
