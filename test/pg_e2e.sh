#!/usr/bin/env bash
# Convergence test: diff(src, tgt) applied to tgt must succeed, leave nothing to re-diff, and match src in pg_dump.
# Usage: PGHOST=localhost PGPORT=5432 PGUSER=postgres PGPASSWORD=x BIN=./bin test/pg_e2e.sh
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
BIN=${BIN:-./bin}
: "${PGHOST:=localhost}" "${PGPORT:=5432}" "${PGUSER:=postgres}"
export PGHOST PGPORT PGUSER SQLDIFFER_PASSWORD=${PGPASSWORD:-x}
work=$(mktemp -d)
src=sqld_e2e_src tgt=sqld_e2e_tgt
psql_() { psql -X -q -v ON_ERROR_STOP=1 "$@"; }
gen() { "$BIN/schema_gen" -t postgres -i "$PGHOST" -p "$PGPORT" -u "$PGUSER" -w "$SQLDIFFER_PASSWORD" -n "$1" -f "$2" >/dev/null; }
body() { grep -v '^\s*$\|^--\|^SET \|^SELECT pg_catalog\|^\\' "$1" || true; }
dump() { pg_dump -s --no-owner --no-privileges "$1" | grep -v '^--\|^SET \|^SELECT pg_catalog\|^\\\(un\)\?restrict\|^$' | sed 's/,$//'; }

for d in $src $tgt; do psql_ -d postgres -c "DROP DATABASE IF EXISTS $d" -c "CREATE DATABASE $d"; done
psql_ -d $src -f "$here/pg/src.sql"
psql_ -d $tgt -f "$here/pg/tgt.sql"

gen $src "$work/src.pbf"
gen $tgt "$work/tgt.pbf"
"$BIN/diff_gen" -f "$work/src.pbf" -d "$work/tgt.pbf" -t postgres -m $tgt -n -o "$work/diff1"
echo "== diff1.sql"; cat "$work/diff1.sql"

echo "== applying diff1 (ON_ERROR_STOP)"
psql_ -d $tgt -f "$work/diff1.sql"

gen $tgt "$work/tgt2.pbf"
"$BIN/diff_gen" -f "$work/src.pbf" -d "$work/tgt2.pbf" -t postgres -m $tgt -n -o "$work/diff2"
fail=0
if [ -n "$(body "$work/diff2.sql")" ]; then
  echo "FAIL: re-diff not empty:"; body "$work/diff2.sql"; fail=1
fi
if ! diff <(dump $src | sort) <(dump $tgt | sort) >"$work/dump.diff"; then
  echo "FAIL: pg_dump drift (< src, > tgt):"; cat "$work/dump.diff"; fail=1
fi
[ $fail = 0 ] && echo "PASS: converged" && rm -rf "$work"
exit $fail
