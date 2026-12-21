begin;
set local search_path=zeta,public;
alter table subscriptions add column agreed_price bigint check(agreed_price>0),
 add column agreed_days integer check(agreed_days>0),
 add check((agreed_price is null)=(agreed_days is null));
create index renewal_due on subscriptions(expires) where agreed_price is not null and not revoked;
commit;
