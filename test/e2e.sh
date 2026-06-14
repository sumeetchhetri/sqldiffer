#!/usr/bin/env bash
# Convergence test for one engine:
#   1. diff(src -> tgt) applies to tgt with stop-on-error
#   2. re-extracting tgt and re-diffing yields nothing
#   3. native schema dumps of src and tgt are identical
#   4. the reverse (rollback) diff applies and restores the original tgt dump
# Usage: BIN=./bin test/e2e.sh <postgres|mysql|oracle|sqlserver>
# Connection settings: see test/engines/<engine>.sh
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
engine=${1:?usage: $0 <postgres|mysql|oracle|sqlserver>}
BIN=$(cd "${BIN:-./bin}" && pwd)
# shellcheck source=/dev/null
. "$here/engines/$engine.sh"

work=$(mktemp -d)
cd "$work"
src=sqld_e2e_src tgt=sqld_e2e_tgt
fail=0
step() { echo "== $*"; }
nonempty() { grep -v '^\s*$\|^--\|^/$' "$1" | e_preamble_filter | grep -q . ; }

step "reset + load fixtures"
e_reset $src $tgt
e_load $src "$here/$engine/src.sql"
e_load $tgt "$here/$engine/tgt.sql"
e_dump $tgt >tgt_orig.dump

step "extract + diff"
e_gen $src src.pbf
e_gen $tgt tgt.pbf
# shellcheck disable=SC2046 # e_diffargs is meant to split
"$BIN/diff_gen" -f src.pbf -d tgt.pbf $(e_diffargs $tgt) -n -r -o diff1 >/dev/null
cat diff1.sql
if [ -f "$here/$engine/expect.txt" ]; then
  while IFS= read -r want; do
    [ -z "$want" ] && continue
    grep -qF -- "$want" diff1.sql || { echo "FAIL: diff1.sql lacks expected line: $want"; fail=1; }
  done <"$here/$engine/expect.txt"
fi

step "apply forward diff (stop on error)"
if ! e_apply $tgt diff1.sql; then echo "FAIL: forward diff did not apply"; exit 1; fi

step "re-diff must be empty"
e_gen $tgt tgt2.pbf
# shellcheck disable=SC2046 # e_diffargs is meant to split
"$BIN/diff_gen" -f src.pbf -d tgt2.pbf $(e_diffargs $tgt) -n -o diff2 >/dev/null
if nonempty diff2.sql; then echo "FAIL: re-diff not empty:"; cat diff2.sql; fail=1; fi
# shellcheck disable=SC2046
if ! "$BIN/diff_gen" -f src.pbf -d tgt2.pbf $(e_diffargs $tgt) -n --exit-code -o diff3 >/dev/null; then
  echo "FAIL: --exit-code reported differences after convergence"; fail=1
fi
rc=0
# shellcheck disable=SC2046
"$BIN/diff_gen" -f src.pbf -d tgt.pbf $(e_diffargs $tgt) -n --exit-code -o diff4 >/dev/null || rc=$?
[ $rc = 1 ] || { echo "FAIL: --exit-code returned $rc for a non-empty diff (want 1)"; fail=1; }

step "native dump src == tgt"
if ! diff <(e_dump $src | sort) <(e_dump $tgt | sort) >dump.diff; then
  echo "FAIL: dump drift (< src, > tgt):"; cat dump.diff; fail=1
fi

step "apply reverse diff, dump must equal original tgt"
if ! e_apply $tgt diff1_r.sql; then
  echo "FAIL: reverse diff did not apply"; fail=1
elif ! diff <(sort tgt_orig.dump) <(e_dump $tgt | sort) >rev.diff; then
  echo "FAIL: reverse drift (< original tgt, > after rollback):"; cat rev.diff; fail=1
fi

if [ $fail = 0 ]; then echo "PASS: $engine converged"; rm -rf "$work"; else echo "artifacts kept in $work"; fi
exit $fail
