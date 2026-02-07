# shellcheck shell=bash
# MySQL / MariaDB adapter for test/e2e.sh. Env: MYHOST MYPORT MYUSER MYPASSWORD
: "${MYHOST:=127.0.0.1}" "${MYPORT:=3306}" "${MYUSER:=root}" "${MYPASSWORD:=root}"
export SQLDIFFER_PASSWORD=$MYPASSWORD MYSQL_PWD=$MYPASSWORD
_my() { mysql -h"$MYHOST" -P"$MYPORT" -u"$MYUSER" "$@"; }
e_reset() { for d in "$@"; do _my -e "DROP DATABASE IF EXISTS $d; CREATE DATABASE $d"; done; }
e_load() { _my "$1" <"$2"; }
e_gen() { "$BIN/schema_gen" -t mysql -i "$MYHOST" -p "$MYPORT" -u "$MYUSER" -n "$1" -f "$2" >/dev/null; }
e_diffargs() { echo "-t mysql -m $1"; }
e_apply() { _my "$1" <"$2"; }
e_preamble_filter() { cat; }
# Column order, AUTO_INCREMENT counters, definers and the db name are not schema differences
e_dump() {
  mysqldump -h"$MYHOST" -P"$MYPORT" -u"$MYUSER" --no-data --skip-comments --skip-dump-date \
    --routines --triggers --skip-add-drop-table "$1" |
    grep -v '^/\*!40\|^/\*!50503\|^$\|^SET \|^DELIMITER\|^;;$' |
    sed -E 's/ AUTO_INCREMENT=[0-9]+//; s/ DEFINER=`[^`]+`@`[^`]+`//g; s/`'"$1"'`\.//g; s/,$//; s/\/\*!50003 //; s/\*\/ *;;$//; s/ \*\/$//'
}
