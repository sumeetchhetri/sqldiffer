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
# Tables and views from mysqldump (AUTO_INCREMENT counters, definers and the db name are not schema);
# routines and triggers from information_schema, since mysqldump prints them exactly as originally typed
e_dump() {
  mysqldump -h"$MYHOST" -P"$MYPORT" -u"$MYUSER" --no-data --skip-comments --skip-dump-date \
    --skip-triggers --skip-add-drop-table "$1" |
    grep -v '^/\*!40\|^/\*!50503\|^$\|^SET ' |
    sed -E 's/ AUTO_INCREMENT=[0-9]+//; s/ DEFINER=`[^`]+`@`[^`]+`//g; s/`'"$1"'`\.//g; s/,$//'
  _my -N "$1" <<'SQL'
SELECT CONCAT_WS(' | ', r.routine_type, r.routine_name, r.dtd_identifier, r.is_deterministic, r.sql_data_access,
  (SELECT GROUP_CONCAT(CONCAT_WS(' ', p.parameter_mode, p.parameter_name, p.dtd_identifier) ORDER BY p.ordinal_position)
     FROM information_schema.parameters p WHERE p.specific_schema = r.routine_schema
     AND p.specific_name = r.specific_name AND p.routine_type = r.routine_type AND p.ordinal_position > 0),
  REPLACE(r.routine_definition, '\n', ' '))
FROM information_schema.routines r WHERE r.routine_schema = DATABASE();
SELECT CONCAT_WS(' | ', 'TRIGGER', trigger_name, event_object_table, action_timing, event_manipulation, action_orientation,
  REPLACE(action_statement, '\n', ' '))
FROM information_schema.triggers WHERE trigger_schema = DATABASE();
SQL
}
