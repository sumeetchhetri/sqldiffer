---
title: Introduction
sidebar_position: 1
slug: /
---

# sqldiffer

sqldiffer compares two database schemas and writes the SQL that turns one into the other. It is two small Go
binaries:

- **`schema_gen`** connects to a database and saves its structure (tables, columns, constraints, indexes, triggers,
  sequences, views, stored procedures and functions, and on PostgreSQL types, extensions, policies and more) to a
  schema file.
- **`diff_gen`** compares two schema files and writes a diff script for the target database, plus, with `-r`, the
  rollback script that undoes it.

Supported engines: **PostgreSQL** (12–17), **MySQL** (8.0, 8.4), **MariaDB** (10.11, 11.4), **Oracle** (23ai Free)
and **SQL Server** (2022, newest). See the [engine support](engines.md) page for what each covers.

```sh
schema_gen -t postgres -i dev-db   -p 5432 -u app -n shop -f dev.pbf
schema_gen -t postgres -i prod-db  -p 5432 -u app -n shop -f prod.pbf
diff_gen   -f dev.pbf -d prod.pbf -t postgres -m shop -n -r -o release
# release.sql   brings prod up to dev
# release_r.sql undoes release.sql
```

## What a diff looks like

Every script starts with a summary line, and every statement that loses data or renames an object is flagged with a
`-- sqldiffer:` comment. On PostgreSQL the script runs in one transaction.

```sql title="release.sql"
-- sqldiffer: 9 statements (1 CREATE, 7 ALTER, 1 DROP); 2 destructive, 1 renamed

BEGIN;

-- sqldiffer: RENAMED index orders_cust -> orders_customer_idx on orders (definition identical)
ALTER INDEX orders_cust RENAME TO orders_customer_idx;

-- sqldiffer: column customer.email changes type character varying(100) -> character varying(200) (may fail or truncate data)
ALTER TABLE customer ALTER COLUMN email TYPE character varying(200) USING email::character varying(200);

-- sqldiffer: DESTRUCTIVE: drops column customer.legacy_code and its data
ALTER TABLE customer DROP COLUMN legacy_code;
...
COMMIT;
```

[Reading a diff](reading-a-diff.md) explains each marker.

## Where to start

| If you want to | Read |
|---|---|
| Install and produce a first diff | [Getting started](getting-started.md) |
| Understand schema files, statement order and rollback | [How it works](how-it-works.md) |
| Review a diff before applying it | [Reading a diff](reading-a-diff.md) |
| Diff several schemas, or map `app` to `app_stg` | [Multiple schemas](multi-schema.md) |
| Check what an engine supports | [Engine support](engines.md) |
| Fail a CI job on schema drift | [Run in CI](run-in-ci.md) |
| Look up a flag or exit code | [`schema_gen`](reference/schema_gen.md) and [`diff_gen`](reference/diff_gen.md) |
| Build from source, without Oracle, or for Windows | [Building](building.md) |

Source: [github.com/sumeetchhetri/sqldiffer](https://github.com/sumeetchhetri/sqldiffer).
