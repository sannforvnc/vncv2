begin;
create schema if not exists zeta;
set local search_path=zeta,public;
create table levels(name text primary key,discount int check(discount between 0 and 100));
insert into levels values ('Regular',10),('Silver',15),('Gold',20),('Platinum',25),('Enterprise',null);
create table profiles(id uuid primary key references auth.users, role text not null default 'customer' check(role in ('customer','support','staff','administrator','superadmin')),level text references levels,applied boolean default false);
create table products(
 id serial primary key,category text not null check(category in ('VPS','J2ME','Cloud','Hosting','cPanel','Digital')),
 title text not null check(length(trim(title)) between 1 and 100), description text not null default '',
 cpu int not null default 0,ram int not null default 0,days int not null default 30 check(days>0),
 price bigint check(price between 1 and 100000000000),cost bigint check(cost>=0),floor_price bigint check(floor_price>=cost),
 stock int not null default 0 check(stock>=0),status text not null default 'simulation' check(status in ('simulation','draft','published','paused','archived')),
 version int not null default 1,
 check(status!='published' or (category in ('Digital','Cloud','cPanel') and price is not null and cost is not null and floor_price is not null and price>=floor_price)));
create table audit_logs(id bigserial primary key,actor uuid references profiles,action text not null,detail jsonb,created timestamptz default now());
create table settings(service text,version int,secret bytea not null,created timestamptz default now(),primary key(service,version));
create table coupons(code text primary key,percent int check(percent between 1 and 100),remaining int check(remaining>=0),expires timestamptz not null);
create table orders(id uuid primary key,owner_id uuid not null references profiles,product int not null references products,title text not null,amount bigint not null check(amount>0),cost bigint not null,fee bigint,coupon text references coupons,status text not null default 'pending',created timestamptz default now(),payment_id text unique,checkout text,live boolean not null);
create index on orders(owner_id,created);
create table payment_events(id text primary key,order_id uuid references orders,kind text,created timestamptz default now());
create table provisioning_jobs(order_id uuid primary key references orders,state text not null default 'manual',delivery bytea);
create table support_tickets(id serial primary key,owner_id uuid references profiles,body text not null,reply text);
do $$declare t text;begin
for t in select tablename from pg_tables where schemaname='zeta' loop
execute format('alter table zeta.%I enable row level security',t);
end loop;
end$$;
revoke all on schema zeta from public;
commit;
