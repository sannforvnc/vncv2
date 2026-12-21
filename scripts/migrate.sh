#!/usr/bin/env bash
# New installations only. Existing unmanaged schemas must be reviewed first.
set -euo pipefail
umask 077
: "${PGDATABASE:?Set PostgreSQL connection variables}"
tmp=$(mktemp)
trap 'rm -f "$tmp"' EXIT
cat > "$tmp" <<'SQL'
begin;
select pg_advisory_xact_lock(1486724001);
do $$ begin
 if to_regclass('auth.users') is null then raise exception 'Missing Supabase Auth schema'; end if;
 if to_regnamespace('zeta') is not null and to_regclass('zeta.schema_versions') is null then
  raise exception 'Unmanaged schema: do not replay migrations';
 end if;
end $$;
create schema if not exists zeta;
create table if not exists zeta.schema_versions(name text primary key, digest text not null, applied timestamptz default now());
alter table zeta.schema_versions enable row level security;
SQL
for file in migrations/*.sql; do
  name=${file##*/}
  [[ $name =~ ^[0-9]{3}\.sql$ && $(head -1 "$file") == 'begin;' && $(tail -1 "$file") == 'commit;' ]] || exit 1
  hash=$(sha256sum "$file" | cut -d' ' -f1)
  cat >>"$tmp" <<SQL
do \$\$ begin
 if exists(select from zeta.schema_versions where name='$name' and digest<>'$hash') then raise exception 'Migration checksum mismatch: $name'; end if;
end \$\$;
select not exists(select from zeta.schema_versions where name='$name') as pending \gset
\if :pending
SQL
  sed '1d;$d' "$file" >>"$tmp"
  cat >>"$tmp" <<SQL
insert into zeta.schema_versions(name,digest) values('$name','$hash');
\endif
SQL
done
echo 'commit;' >>"$tmp"
psql -qX -v ON_ERROR_STOP=1 -f "$tmp"
