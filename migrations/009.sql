begin;
set local search_path=zeta,public;
create table price_rules(
 id bigserial primary key,product int not null references products,kind text not null check(kind in ('promo','reseller','customer','loyalty')),
 amount bigint not null check(amount between 1 and 100000000000), customer uuid references profiles, threshold int,
 starts timestamptz not null,ends timestamptz not null,enabled boolean not null default true,
 check(ends>starts),check((kind='customer')=(customer is not null)),check(kind!='loyalty' or (threshold is not null and threshold>0)));
create index on price_rules(product,starts,ends) where enabled;
create index on orders(owner_id,product) where status='paid' and kind='purchase';
create table price_history(id bigserial primary key, product int not null references products,previous bigint,current_price bigint,changed timestamptz not null default now());
alter table price_history enable row level security;
alter table price_rules enable row level security;
create function zeta.track_price() returns trigger language plpgsql set search_path=zeta,pg_catalog as $$
begin
 insert into price_history(product,previous,current_price) values(new.id,old.price,new.price);
 return new;
end $$;
create trigger track_price after update of price on products for each row when (old.price is distinct from new.price) execute function zeta.track_price();

-- Choose the cheapest applicable offer. Apply a voucher only at checkout.
create function zeta.quote(p zeta.products,buyer uuid) returns bigint language sql stable set search_path=zeta,pg_catalog as $$
 select case when p.status!='published' then p.price else least(
 p.price-p.price*coalesce((select l.discount from profiles a join levels l on l.name=a.level where a.id=buyer),0)/100,
 (select min(r.amount) from price_rules r where r.product=p.id and r.enabled and r.starts<=now() and now()<r.ends and r.amount>=p.floor_price and
 (r.kind='promo' or r.customer=buyer or
 (r.kind='reseller' and exists(select from profiles where id=buyer and level is not null)) or
 (r.kind='loyalty' and r.threshold<=(select count(*) from orders where owner_id=buyer and product=p.id and status='paid' and kind='purchase'))))
 ) end;
$$;
commit;
