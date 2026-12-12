# shellcheck shell=bash
# SQL Server adapter for test/e2e.sh. Env: MSHOST MSPORT MSUSER MSPASSWORD (used by schema_gen),
# SQLCMD (command prefix running sqlcmd) and SQLCMD_SERVER (server address as sqlcmd sees it)
: "${MSHOST:=localhost}" "${MSPORT:=1433}" "${MSUSER:=sa}" "${MSPASSWORD:=Sqld1ffer!}"
: "${SQLCMD:=sqlcmd -C -b}" "${SQLCMD_SERVER:=$MSHOST,$MSPORT}"
export SQLDIFFER_PASSWORD=$MSPASSWORD
# -I: QUOTED_IDENTIFIER ON (sqlcmd defaults to OFF); -b: stop with an error code on the first error
_sqlcmd() {
  local db=$1
  shift
  $SQLCMD -S "$SQLCMD_SERVER" -U "$MSUSER" -P "$MSPASSWORD" -I -d "$db" "$@" -i /dev/stdin
}
e_reset() {
  for d in "$@"; do
    _sqlcmd master >/dev/null <<SQL
IF DB_ID('$d') IS NOT NULL BEGIN ALTER DATABASE [$d] SET SINGLE_USER WITH ROLLBACK IMMEDIATE; DROP DATABASE [$d]; END
GO
CREATE DATABASE [$d]
GO
SQL
  done
}
e_load() { _sqlcmd "$1" <"$2" >/dev/null; }
e_gen() { "$BIN/schema_gen" -t sqlserver -i "$MSHOST" -p "$MSPORT" -u "$MSUSER" -n "$1" -f "$2" >/dev/null; }
e_diffargs() { echo "-t sqlserver -m $1"; }
e_apply() { _sqlcmd "$1" <"$2" >/dev/null; }
e_preamble_filter() { grep -v '^GO$\|^SET ANSI_NULLS ON$\|^SET QUOTED_IDENTIFIER ON$'; }
# Catalog listing of the default schema; system-generated constraint names (PK__t__hash) normalised.
# -y 0 keeps long values (module definitions) whole; it also drops column headers, and sqlcmd 18.x
# rejects it combined with -h
e_dump() {
  _sqlcmd "$1" -y 0 <<'SQL' | sed -E 's/(PK|UQ|FK|DF|CK)__[A-Za-z0-9_]*__[0-9A-F]{8,16}/\1__SYS/g; s/[[:space:]]+$//; /^$/d'
SET NOCOUNT ON;
SELECT 'COL|' + t.name + '|' + c.name + '|' + TYPE_NAME(c.user_type_id) + '|' + CAST(c.max_length AS varchar(10)) + '|'
  + CAST(c.precision AS varchar(10)) + '|' + CAST(c.scale AS varchar(10)) + '|' + CAST(c.is_nullable AS varchar(1)) + '|'
  + CAST(c.is_identity AS varchar(1))
FROM sys.columns c JOIN sys.tables t ON t.object_id = c.object_id WHERE t.schema_id = SCHEMA_ID();
SELECT 'KEY|' + t.name + '|' + kc.name + '|' + (kc.type COLLATE DATABASE_DEFAULT) + '|' + CAST(i.type AS varchar(2)) + '|'
  + (SELECT STRING_AGG(CAST(col.name AS nvarchar(max)), ',') WITHIN GROUP (ORDER BY ic.key_ordinal)
     FROM sys.index_columns ic JOIN sys.columns col ON col.object_id = ic.object_id AND col.column_id = ic.column_id
     WHERE ic.object_id = i.object_id AND ic.index_id = i.index_id AND ic.key_ordinal > 0)
FROM sys.key_constraints kc JOIN sys.tables t ON t.object_id = kc.parent_object_id
JOIN sys.indexes i ON i.object_id = kc.parent_object_id AND i.index_id = kc.unique_index_id WHERE t.schema_id = SCHEMA_ID();
SELECT 'FK|' + OBJECT_NAME(fk.parent_object_id) + '|' + fk.name + '|' + OBJECT_NAME(fk.referenced_object_id) + '|'
  + CAST(fk.delete_referential_action AS varchar(2)) + '|'
  + (SELECT STRING_AGG(COL_NAME(fkc.parent_object_id, fkc.parent_column_id) + '>' + COL_NAME(fkc.referenced_object_id, fkc.referenced_column_id), ',')
       WITHIN GROUP (ORDER BY fkc.constraint_column_id)
     FROM sys.foreign_key_columns fkc WHERE fkc.constraint_object_id = fk.object_id)
FROM sys.foreign_keys fk WHERE fk.schema_id = SCHEMA_ID();
SELECT 'CHK|' + OBJECT_NAME(parent_object_id) + '|' + name + '|' + definition FROM sys.check_constraints WHERE schema_id = SCHEMA_ID();
SELECT 'DF|' + OBJECT_NAME(parent_object_id) + '|' + COL_NAME(parent_object_id, parent_column_id) + '|' + name + '|' + definition
FROM sys.default_constraints WHERE schema_id = SCHEMA_ID();
SELECT 'IDX|' + t.name + '|' + i.name + '|' + CAST(i.is_unique AS varchar(1)) + '|' + CAST(i.type AS varchar(2)) + '|'
  + ISNULL(i.filter_definition, '') + '|'
  + (SELECT STRING_AGG(CAST(col.name AS nvarchar(max)) + CASE WHEN ic.is_descending_key = 1 THEN ' DESC' ELSE '' END
       + CASE WHEN ic.is_included_column = 1 THEN ' INCL' ELSE '' END, ',') WITHIN GROUP (ORDER BY ic.index_column_id)
     FROM sys.index_columns ic JOIN sys.columns col ON col.object_id = ic.object_id AND col.column_id = ic.column_id
     WHERE ic.object_id = i.object_id AND ic.index_id = i.index_id)
FROM sys.indexes i JOIN sys.tables t ON t.object_id = i.object_id
WHERE t.schema_id = SCHEMA_ID() AND i.type IN (1, 2) AND i.is_primary_key = 0 AND i.is_unique_constraint = 0;
SELECT 'SEQ|' + name + '|' + CAST(increment AS varchar(40)) + '|' + CAST(minimum_value AS varchar(40)) + '|'
  + CAST(maximum_value AS varchar(40)) + '|' + CAST(is_cycling AS varchar(1)) + '|' + CAST(is_cached AS varchar(1)) + '|'
  + ISNULL(CAST(cache_size AS varchar(20)), '')
FROM sys.sequences WHERE schema_id = SCHEMA_ID();
SELECT 'MOD|' + (o.type COLLATE DATABASE_DEFAULT) + '|' + o.name + '|' + REPLACE(REPLACE(m.definition, CHAR(13), ' '), CHAR(10), ' ')
FROM sys.sql_modules m JOIN sys.objects o ON o.object_id = m.object_id WHERE o.schema_id = SCHEMA_ID();
GO
SQL
}
