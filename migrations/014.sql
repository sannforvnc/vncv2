begin;
set local search_path=zeta,public;
-- Only a trusted provisioning workflow may create mappings, never the customer.
create table vps_instances(
 order_id uuid primary key references subscriptions, service text not null references provider_accounts,
 external_id text not null, address inet not null, host_key text not null,
 login text not null check(login ~ '^[a-z_][a-z0-9_-]{0,31}$'),
 state text not null check(state in ('running','stopped','pending','deleted')),
 unique(service,external_id),
 check(family(address)=4 and masklen(address)=32)
);
create table console_tickets(
 digest bytea primary key, owner_id uuid not null references profiles, order_id uuid not null references vps_instances,
 expires timestamptz not null
);
create index on console_tickets(expires);
alter table console_tickets enable row level security;
alter table vps_instances enable row level security;
create view console_targets with (security_invoker=true) as
 select v.order_id,o.owner_id,s.expires,host(v.address) address,v.host_key,v.login
 from orders o join subscriptions s on s.order_id=o.id join vps_instances v on v.order_id=o.id
 where o.status='paid' and o.live and o.category='VPS' and v.state='running' and not s.revoked and s.expires>now();
commit;
