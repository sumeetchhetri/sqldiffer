# shellcheck shell=bash
# Oracle adapter for test/e2e.sh. Each "database" is a schema user in the PDB.
# Env: ORAHOST ORAPORT ORASERVICE ORASYSPW (SYSTEM password), SQLPLUS (command prefix)
# SQLPLUS defaults to the sqlplus inside the gvenzl/oracle-free container named "ora".
# ORASQLPLUSADDR: host:port as seen by SQLPLUS (differs from ORAHOST:ORAPORT when sqlplus runs in the container).
: "${ORAHOST:=localhost}" "${ORAPORT:=1521}" "${ORASERVICE:=FREEPDB1}" "${ORASYSPW:=orapass}"
: "${SQLPLUS:=docker exec -i ora sqlplus -s}"
export SQLDIFFER_PASSWORD=p
_sqlplus() { # user password < script ; prints output, fails on any SQL/SP2/PLS error
  local out rc=0
  out=$({ echo "WHENEVER SQLERROR EXIT FAILURE"; echo "WHENEVER OSERROR EXIT FAILURE"
          echo "SET FEEDBACK OFF ECHO OFF HEADING OFF PAGESIZE 0 LINESIZE 32767 LONG 1000000 LONGCHUNKSIZE 1000000 TRIMSPOOL ON"
          cat; echo; echo "EXIT"; } | $SQLPLUS "$1/$2@${ORASQLPLUSADDR:-$ORAHOST:$ORAPORT}/$ORASERVICE") || rc=$?
  printf '%s\n' "$out"
  if [ $rc != 0 ] || grep -q "SP2-\|ORA-\|PLS-" <<<"$out"; then
    grep -B2 "SP2-\|ORA-\|PLS-" <<<"$out" >&2
    return 1
  fi
}
e_reset() {
  for u in "$@"; do
    _sqlplus system "$ORASYSPW" >/dev/null 2>&1 <<EOF
BEGIN EXECUTE IMMEDIATE 'DROP USER $u CASCADE'; EXCEPTION WHEN OTHERS THEN IF SQLCODE != -1918 THEN RAISE; END IF; END;
/
CREATE USER $u IDENTIFIED BY p QUOTA UNLIMITED ON users;
GRANT CREATE SESSION, CREATE TABLE, CREATE VIEW, CREATE SEQUENCE, CREATE PROCEDURE, CREATE TRIGGER, SELECT_CATALOG_ROLE TO $u;
EOF
  done
}
e_load() { _sqlplus "$1" p <"$2" >/dev/null; }
e_gen() { "$BIN/schema_gen" -t oracle -i "$ORAHOST" -p "$ORAPORT" -u "$1" -n "$ORASERVICE" -f "$2" >/dev/null; }
e_diffargs() { echo "-t oracle -m $ORASERVICE"; }
e_apply() { _sqlplus "$1" p <"$2" >/dev/null; }
e_preamble_filter() { cat; }
# DDL of every user object, schema-neutral, without storage clauses; system-generated names normalised.
# START WITH is the sequence's current value, and Oracle cannot remove a default (DEFAULT NULL is equivalent)
e_dump() {
  _sqlplus "$1" p <<'EOF' | sed -E 's/SYS_C[0-9]+/SYS_C/g; s/[[:space:]]+$//; /^$/d; s/,$//; s/ START WITH [0-9]+//; s/ DEFAULT NULL$//' | { grep -v '^ *USING INDEX *$' || true; }
BEGIN
  DBMS_METADATA.SET_TRANSFORM_PARAM(DBMS_METADATA.SESSION_TRANSFORM, 'EMIT_SCHEMA', FALSE);
  DBMS_METADATA.SET_TRANSFORM_PARAM(DBMS_METADATA.SESSION_TRANSFORM, 'SEGMENT_ATTRIBUTES', FALSE);
  DBMS_METADATA.SET_TRANSFORM_PARAM(DBMS_METADATA.SESSION_TRANSFORM, 'STORAGE', FALSE);
  DBMS_METADATA.SET_TRANSFORM_PARAM(DBMS_METADATA.SESSION_TRANSFORM, 'SQLTERMINATOR', FALSE);
END;
/
SELECT DBMS_METADATA.GET_DDL(REPLACE(object_type, ' ', '_'), object_name)
FROM user_objects
WHERE object_type IN ('TABLE','VIEW','SEQUENCE','FUNCTION','PROCEDURE','TRIGGER','PACKAGE')
ORDER BY object_type, object_name;
EOF
}
