#!/usr/bin/env bash
# Load a strict subset of systemd EnvironmentFile syntax, never shell code.
load_config(){
 local file=$1 line key val decoded
 [[ -f $file && ! -L $file && $(stat -c '%u:%a' "$file") == 0:600 ]] || { echo "Require root-owned mode 600: $file" >&2; return 1; }
 unset DATABASE_URL PGHOST PGUSER PGPORT PGDATABASE PGPASSWORD PGPASSWORD_BASE64 PGSSLMODE PGSSLROOTCERT PGHOSTADDR PGSERVICE SUPABASE_URL SUPABASE_PUBLISHABLE_KEY MASTER_KEY_BASE64 ZETA_FIRST_OWNER ZETA_FIRST_MODE J2ME_STORAGE_SEALED ZETA_REQUIRE_AUTH ZETA_EMULATOR_ENABLED
 while IFS= read -r line || [[ -n $line ]]; do
  [[ -z $line || $line == '#'* ]] && continue
  [[ $line =~ ^([A-Z0-9_]+)=(.*)$ ]] || return 1
  key=${BASH_REMATCH[1]}
  val=${BASH_REMATCH[2]}
  [[ -z $val ]] && continue
  [[ $val =~ ^[a-zA-Z0-9_./:@%+=,~-]+$ ]] || { echo "Unsupported characters in $key" >&2; return 1; }
  case $key in
   PGHOST|PGPORT|PGUSER|PGDATABASE|PGPASSWORD|PGPASSWORD_BASE64|PGSSLMODE|PGSSLROOTCERT|SUPABASE_URL|SUPABASE_PUBLISHABLE_KEY|MASTER_KEY_BASE64|ZETA_REQUIRE_AUTH|ZETA_EMULATOR_ENABLED|ZETA_FIRST_OWNER|ZETA_FIRST_MODE|J2ME_STORAGE_SEALED) export "$key=$val";;
   *) echo "Unsupported key $key" >&2; return 1;;
  esac
 done < "$file"
 if [[ -n ${PGPASSWORD_BASE64:-} ]]; then
  [[ -z ${PGPASSWORD:-} && ${#PGPASSWORD_BASE64} -le 5464 && $PGPASSWORD_BASE64 =~ ^[A-Za-z0-9+/]+=*$ ]] || return 1
  decoded=$(printf '%s' "$PGPASSWORD_BASE64" | base64 -d) || return 1
  [[ -n $decoded && $decoded != *$'\r'* && $decoded != *$'\n'* && $(printf '%s' "$decoded" | base64 -w0) == "$PGPASSWORD_BASE64" ]] || return 1
  export PGPASSWORD=$decoded
  unset decoded PGPASSWORD_BASE64
 fi
 : "${PGHOST:?}" "${PGUSER:?}" "${PGDATABASE:?}" "${MASTER_KEY_BASE64:?}"
 [[ $PGDATABASE =~ ^[a-zA-Z0-9_-]+$ && $MASTER_KEY_BASE64 =~ ^[A-Za-z0-9+/]{43}=$ && ${ZETA_EMULATOR_ENABLED:-0} == 0 ]] || return 1
 if [[ $PGHOST != /var/run/postgresql && $PGHOST != 127.0.0.1 ]]; then
  [[ ${PGSSLMODE:-} == verify-full && ( ${PGSSLROOTCERT:-} == /etc/ssl/certs/ca-certificates.crt || ${PGSSLROOTCERT:-} == /opt/zetacloud/supabase-root-2021.crt ) && ${ZETA_REQUIRE_AUTH:-} == 1 ]] || return 1
 fi
 if [[ ${ZETA_REQUIRE_AUTH:-} == 1 ]]; then
  [[ ${SUPABASE_URL:-} =~ ^https://[a-z0-9.-]+$ && ( ${SUPABASE_PUBLISHABLE_KEY:-} == sb_publishable_* || ${SUPABASE_PUBLISHABLE_KEY:-} == eyJ*.*.* ) ]] || return 1
 fi
 [[ ${ZETA_FIRST_MODE:-staging} =~ ^(staging|public)$ ]] || return 1
 [[ -z ${ZETA_FIRST_OWNER:-} || $ZETA_FIRST_OWNER =~ ^[0-9a-f-]{36}$ ]] || return 1
 export BACKUP_KEY_FILE=/etc/zetacloud/backup.key PGCONNECT_TIMEOUT=10
}
