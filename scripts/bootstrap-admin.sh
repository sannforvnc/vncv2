#!/usr/bin/env bash
set -euo pipefail
: "${PGDATABASE:?Set the target PostgreSQL database}"
psql -X -v ON_ERROR_STOP=1 -v uid="${1:?Provide the verified Supabase user UUID}" <<'SQL'
begin;
lock table zeta.profiles in share row exclusive mode;
insert into zeta.profiles(id)
 select id from auth.users where id=:'uid'::uuid and email_confirmed_at is not null
 on conflict(id) do nothing;
with promoted as (
 update zeta.profiles p set role='superadmin'
 from auth.users u where p.id=u.id and u.id=:'uid'::uuid
 and u.email_confirmed_at is not null
 and (p.role='superadmin' or not exists(select from zeta.profiles where role='superadmin'))
 returning p.id
) insert into zeta.audit_logs(actor,action) select id,'bootstrap' from promoted;
select :ROW_COUNT = 1 as promoted \gset
\if :promoted
commit;
\else
rollback;
\echo 'Expected verified profile and no existing superadmin'
do $$ begin raise exception 'Bootstrap rejected'; end $$;
\endif
SQL
