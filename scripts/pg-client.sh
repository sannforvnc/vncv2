#!/usr/bin/env bash
# pg_dump from a newer major can emit SQL that the source server cannot restore.
select_pg_client(){
 local version major tools
 version=$(psql -XAt -v ON_ERROR_STOP=1 -c 'show server_version_num')
 [[ $version =~ ^[0-9]+$ ]]
 major=$((version/10000))
 tools="/usr/lib/postgresql/$major/bin"
 if [[ -x $tools/pg_dump && -x $tools/pg_restore ]]; then
  export PATH="$tools:$PATH"
 fi
 for program in pg_dump pg_restore; do
  if [[ $("$program" --version | awk '{print int($3)}') != "$major" ]]; then
   echo "Install postgresql-client-$major to match database server" >&2
   return 1
  fi
 done
}
