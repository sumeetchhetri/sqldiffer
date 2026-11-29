---
title: Multiple schemas
sidebar_position: 5
---

# Multiple schemas

By default `schema_gen` extracts one schema: on PostgreSQL the one named by `-s` (default `public`), on MySQL and
MariaDB the database named by `-n`, on Oracle the login user's schema and on SQL Server the login's default schema.

On **PostgreSQL** and **MySQL/MariaDB**, `--schemas` extracts several into one file:

| `--schemas` | Extracts |
|---|---|
| `main` (default) | The one schema above |
| `all` | Every user schema. PostgreSQL skips `pg_catalog`, `information_schema`, `pg_toast`, temporary schemas and schemas owned by an extension; MySQL skips `mysql`, `sys`, `performance_schema` and `information_schema` |
| `a,b,c` | The listed schemas |

On MySQL and MariaDB a schema is a database, so `all` means every non-system database on the server, whatever `-n`
names. Oracle and SQL Server reject `all` and lists: their extraction is bound to the login's schema.

```sh
schema_gen -t postgres -i dev  -p 5432 -u app -n shop --schemas=all -f dev.pbf
schema_gen -t postgres -i prod -p 5432 -u app -n shop --schemas=all -f prod.pbf
diff_gen -f dev.pbf -d prod.pbf -t postgres -m shop -n -o release
```

## What the diff does

- Schemas are paired by name. A schema only in the source is created (`CREATE SCHEMA`, on MySQL `CREATE DATABASE`); a
  schema only in the target is dropped last, flagged `DESTRUCTIVE: drops schema …`. PostgreSQL's `DROP SCHEMA` has
  no `CASCADE`, so anything left in it makes the drop fail rather than vanish.
- Each phase (see [statement order](how-it-works.md#statement-order)) runs for every schema before the next phase
  starts, so a foreign key or view in one schema finds the tables of another.
- Schemas are ordered so that one whose views reference another comes after it.
- The script switches schema with `SET search_path = <schema>, pg_catalog;` (PostgreSQL) or `USE <schema>;`
  (MySQL), and the DDL itself is unqualified, as in single-schema output.

## Mapping schema names: `--schema-map`

When the same schema has different names on each side, such as `app` in development and `app_stg` in staging, map
source names to target names:

```sh
diff_gen -f dev.pbf -d stg.pbf -t postgres -m shop -n --schema-map app=app_stg -o release
```

Pairs are comma-separated (`app=app_stg,core=core_stg`). Unmapped schemas keep their names. Qualified references to a
mapped schema (`app.t`, `"app".t`, `` `app`.t ``) inside view, constraint, index, default, trigger and routine
definitions are rewritten too. That rewrite is textual, so a table alias spelled like a mapped schema name would be
rewritten as well.

`diff_gen` stops with an error when:

- `--schema-map` is used with single-schema files;
- two source schemas map to the same target schema;
- a multi-schema file is diffed for Oracle or SQL Server.
