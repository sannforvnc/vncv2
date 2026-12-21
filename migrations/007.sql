begin;
set local search_path=zeta,public;
-- Historical attempts cannot be correlated by this new server-only reference.
alter table orders add column merchant_ref uuid unique;
alter table orders alter column merchant_ref set default gen_random_uuid();
create index missing_payment on orders(check_after) where not live and status='pending' and payment_id is null and merchant_ref is not null;
commit;
