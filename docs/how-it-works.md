---
title: How it works
sidebar_position: 3
---

# How it works

## Schema files

`schema_gen` reads the database catalog and writes a **schema file**: a protocol-buffers binary (`protos/differ.proto`)
holding every object it extracted, with its definition as the database reports it. The default name is
`schema_<epoch-ms>.pbf`; `-f` sets it. A schema file contains no data, only structure.

Each file records the engine it came from and a **format version** (currently 4). `diff_gen` stops with exit code 2
when:

- the two files come from different engines, or from an engine other than `-t`;
  `Schema file types (source POSTGRESQL, target POSTGRESQL) do not match -t mysql`
- either file was written by another format version;
  `Schema files were produced by a different sqldiffer version (...); regenerate both with this version's schema_gen`

So after upgrading sqldiffer, extract both sides again.

If the target file does not exist, `diff_gen` warns and diffs against an empty database, producing a script that
creates the whole source schema:

```
WARNING: target schema file prod.pbf not found, diffing against an EMPTY database
```

## Direction

`diff_gen -f SOURCE -d TARGET` writes the SQL that, run on the **target**, makes it match the **source**. With `-r` it
also writes the reverse script, which also runs on the target: applied after the forward script, it restores the
target's original structure. Both scripts are generated from the two schema files alone; they never read the
database.

## Statement order

Statements are emitted in phases, so each one finds what it depends on:

1. Database and schema creation (only when the target lacks them).
2. Sequences; PostgreSQL extensions and types.
3. Drops that would block table changes: triggers, views (including views over a column whose type changes),
   foreign keys, then other constraints and indexes.
4. Index and constraint renames.
5. Table creates and alters, partitions, then sequence drops (after the tables, since a column default may still
   use the sequence) and view creates.
6. Stored procedures and functions.
7. Triggers.
8. New indexes, constraints, and foreign keys last; PostgreSQL comments, row-level security and policies; late
   drops of old types.

Within a phase, objects are sorted by name, so the output does not depend on catalog order and the same two files
always give the same script. With several schemas, each phase runs for every schema before the next phase starts
(see [Multiple schemas](multi-schema.md)).

Views that call functions created later in the same script are a known gap: there is no single dependency graph
across views, functions, triggers and types yet.

## One file or several

`-n` writes everything to `<prefix>.sql` (and `<prefix>_r.sql`). Without it, the phases go to separate files, each
with its own preface; apply them in this order:

| File | Holds |
|---|---|
| `<prefix>_db.sql` | `CREATE DATABASE` / schema statements |
| `<prefix>_seq.sql` | sequences, PostgreSQL extensions and types |
| `<prefix>_tab.sql` | blocking drops, renames, tables, views |
| `<prefix>_spc.sql` | stored procedures and functions |
| `<prefix>_trg.sql` | triggers |
| `<prefix>_msc.sql` | indexes, constraints, foreign keys, comments, policies, late drops |

Rollback files carry `_r` before `.sql` (`<prefix>_tab_r.sql`). A file with nothing to say is not written, and a
stale one from an earlier run with the same prefix is removed. Without `-o` the prefix is `diff_<epoch-ms>`.

## Transactions

PostgreSQL DDL is transactional, so a PostgreSQL script with any statements is wrapped in `BEGIN;` … `COMMIT;`: if
one statement fails, nothing is applied. `--no-transaction` turns this off (needed, for example, for
`CREATE INDEX CONCURRENTLY` edits made by hand). In multi-file mode each file is its own transaction.

MySQL, MariaDB and Oracle commit DDL implicitly, statement by statement, and SQL Server output is not wrapped yet.
On those engines, apply with stop-on-error and keep the rollback script at hand.

## Verified by convergence

Every engine is tested the same way (`test/e2e.sh`, run in CI against real servers):

1. Load two fixture schemas, extract both, diff with `-n -r`.
2. Apply the forward diff to the target, stopping at the first error.
3. Extract the target again and diff: the result must be empty, and `--exit-code` must return 0.
4. The engine's native schema dumps of source and target must be identical.
5. Apply the rollback: the target's dump must equal its original.

`test/e2e_schemas.sh` does the same for multi-schema files on PostgreSQL and MySQL/MariaDB.
