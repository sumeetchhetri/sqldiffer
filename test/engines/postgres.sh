# shellcheck shell=bash
# PostgreSQL adapter for test/e2e.sh. Env: PGHOST PGPORT PGUSER PGPASSWORD
: "${PGHOST:=localhost}" "${PGPORT:=5432}" "${PGUSER:=postgres}" "${PGPASSWORD:=postgres}"
export PGHOST PGPORT PGUSER PGPASSWORD SQLDIFFER_PASSWORD=$PGPASSWORD
_psql() { psql -X -q -v ON_ERROR_STOP=1 "$@"; }
e_reset() { for d in "$@"; do _psql -d postgres -c "DROP DATABASE IF EXISTS $d" -c "CREATE DATABASE $d"; done; }
e_load() { _psql -d "$1" -f "$2"; }
e_gen() { "$BIN/schema_gen" -t postgres -i "$PGHOST" -p "$PGPORT" -u "$PGUSER" -n "$1" -f "$2" >/dev/null; }
e_diffargs() { echo "-t postgres -m $1"; }
e_apply() { _psql -d "$1" -f "$2"; }
e_preamble_filter() { grep -v '^SET \|^SELECT pg_catalog\|^\\'; }
# ADD COLUMN appends, so column order and trailing commas legitimately differ
e_dump() {
  pg_dump -s --no-owner --no-privileges "$1" |
    grep -v '^--\|^SET \|^SELECT pg_catalog\|^\\\(un\)\?restrict\|^$\|SET (pg_attver=' | sed 's/,$//'
}
