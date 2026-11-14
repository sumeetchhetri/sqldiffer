#!/usr/bin/env bash
# Multi-schema convergence test (schema_gen --schemas, diff_gen --schema-map):
# cross-schema FKs and views, a schema only in the source (created) and one only in the target (dropped).
# Same steps as test/e2e.sh. Usage: BIN=./bin test/e2e_schemas.sh <postgres|mysql>
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
engine=${1:?usage: $0 <postgres|mysql>}
BIN=$(cd "${BIN:-./bin}" && pwd)
# shellcheck source=/dev/null
. "$here/engines/$engine.sh"

case $engine in
postgres)
  src=sqld_ms_src tgt=sqld_ms_tgt
  map="app=app_stg"
  reset() { e_reset $src $tgt; e_load $src "$here/schemas/postgres/src.sql"; e_load $tgt "$here/schemas/postgres/tgt.sql"; }
  # gen <db> <file> [schemas]
  gen() { "$BIN/schema_gen" -t postgres -i "$PGHOST" -p "$PGPORT" -u "$PGUSER" -n "$1" --schemas=all -f "$2" >/dev/null; }
  apply() { e_apply $tgt "$1"; }
  # perl, not sed: BSD sed (macOS) has no \b
  dump_src() { e_dump $src | perl -pe 's/\bapp\b/app_stg/g'; }
  dump_tgt() { e_dump $tgt; }
  dbargs="-t postgres -m $tgt"
  ;;
mysql)
  src=sqld_ms tgt=sqld_mt
  map="sqld_ms_core=sqld_mt_core,sqld_ms_app=sqld_mt_app,sqld_ms_fresh=sqld_mt_fresh"
  reset() {
    for s in core app fresh old; do
      _my -e "SET FOREIGN_KEY_CHECKS = 0; DROP DATABASE IF EXISTS sqld_ms_$s; DROP DATABASE IF EXISTS sqld_mt_$s"
    done
    _my <"$here/schemas/mysql/src.sql"
    _my <"$here/schemas/mysql/tgt.sql"
  }
  existing() { _my -N -e "SELECT GROUP_CONCAT(schema_name ORDER BY schema_name) FROM information_schema.schemata WHERE schema_name LIKE '$1\\_%'"; }
  gen() { "$BIN/schema_gen" -t mysql -i "$MYHOST" -p "$MYPORT" -u "$MYUSER" -n "$1" --schemas="$(existing "$1")" -f "$2" >/dev/null; }
  apply() { _my <"$1"; }
  dumpall() { for d in $(existing "$1" | tr , ' '); do echo "## ${d#"$1"_}"; e_dump "$d"; done; }
  dump_src() { dumpall $src | sed 's/sqld_ms_/sqld_mt_/g'; }
  dump_tgt() { dumpall $tgt; }
  dbargs="-t mysql -m $tgt"
  ;;
*) echo "multi-schema test supports postgres and mysql" >&2; exit 2 ;;
esac

work=$(mktemp -d)
cd "$work"
fail=0
step() { echo "== $*"; }
nonempty() { grep -v '^\s*$\|^--\|^/$\|^USE \|^SET search_path' "$1" | e_preamble_filter | grep -q . ; }

step "reset + load fixtures"
reset
dump_tgt >tgt_orig.dump

step "extract + diff"
gen $src src.pbf
gen $tgt tgt.pbf
# shellcheck disable=SC2086
"$BIN/diff_gen" -f src.pbf -d tgt.pbf $dbargs --schema-map "$map" -n -r -o diff1 >/dev/null
cat diff1.sql

step "apply forward diff (stop on error)"
if ! apply diff1.sql; then echo "FAIL: forward diff did not apply"; exit 1; fi

step "re-diff must be empty"
gen $tgt tgt2.pbf
# shellcheck disable=SC2086
"$BIN/diff_gen" -f src.pbf -d tgt2.pbf $dbargs --schema-map "$map" -n -o diff2 >/dev/null
if nonempty diff2.sql; then echo "FAIL: re-diff not empty:"; cat diff2.sql; fail=1; fi

step "native dump src == tgt (source schema names mapped)"
if ! diff <(dump_src | sort) <(dump_tgt | sort) >dump.diff; then
  echo "FAIL: dump drift (< src, > tgt):"; cat dump.diff; fail=1
fi

step "apply reverse diff, dump must equal original tgt"
if ! apply diff1_r.sql; then
  echo "FAIL: reverse diff did not apply"; fail=1
elif ! diff <(sort tgt_orig.dump) <(dump_tgt | sort) >rev.diff; then
  echo "FAIL: reverse drift (< original tgt, > after rollback):"; cat rev.diff; fail=1
fi

if [ $fail = 0 ]; then echo "PASS: $engine multi-schema converged"; rm -rf "$work"; else echo "artifacts kept in $work"; fi
exit $fail
