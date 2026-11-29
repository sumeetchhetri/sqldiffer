---
title: Reading a diff
sidebar_position: 4
---

# Reading a diff

A diff script is ordinary SQL for the target engine. Everything sqldiffer wants you to notice is a comment that starts
with `-- sqldiffer:`, so a review can start with:

```sh
grep -n -- '-- sqldiffer:' release.sql
```

## The summary line

The first line counts the statements and the flagged ones:

```sql
-- sqldiffer: 9 statements (1 CREATE, 7 ALTER, 1 DROP); 2 destructive, 1 renamed
```

With nothing to change, the file holds only:

```sql
-- sqldiffer: no differences
```

## Markers

| Marker | Meaning | What to check |
|---|---|---|
| `DESTRUCTIVE: drops table T and all its data` | The table exists only in the target | That it is really unused, or back it up |
| `DESTRUCTIVE: drops column T.C and its data` | The column exists only in the target | Data you need to keep or migrate first |
| `DESTRUCTIVE: drops sequence S (its current value is lost)` | The sequence exists only in the target | Code that relies on its current value |
| `DESTRUCTIVE: drops schema S` | Multi-schema files: the schema exists only in the target | Everything in it goes |
| `DESTRUCTIVE: drops <type> <name>` | PostgreSQL types and other extended objects only in the target | Columns that may still use them |
| `column T.C changes type A -> B (may fail or truncate data)` | `ALTER COLUMN … TYPE` | Values that do not fit the new type |
| `RENAMED index A -> B on T (definition identical)` (or `constraint`) | Same definition, different name: renamed in place (`--renames=apply`) | Nothing to lose; the rename keeps the index |
| `… has the same definition as …; not renamed (--renames=report)` | As above, but only noted: no statement is written | The object keeps its target name |
| `… matches … (both system-generated names), left as is` | Two engine-generated names (Oracle `SYS_C…`, for example) for the same definition | Nothing: no statement is written |
| `<type> changes; recreated and columns converted through text …` | PostgreSQL enum, domain or composite type rebuilt | Values the new type rejects; views and routines over those columns block it |
| `partitioning of T changes (…); not altered, recreate the table to apply` | PostgreSQL partition key changed | Rebuilding the table yourself |
| `IDENTITY differs on T.C; SQL Server cannot alter it in place …` | SQL Server identity changed | Rebuilding the column yourself |

Destructive statements stay executable: sqldiffer flags them rather than leaving them out, so the script still makes
the target match the source. If you want a statement skipped, delete or comment it in the script.

## Renames

An index or constraint present on both sides with the same definition but a different name is a rename, not a drop
and a create. `--renames` decides what happens:

| `--renames` | Output |
|---|---|
| `apply` (default) | `ALTER INDEX … RENAME TO …` / `ALTER TABLE … RENAME CONSTRAINT …`, flagged `RENAMED` |
| `report` | A note only; the object keeps its target name (and the next diff notes it again) |
| `ignore` | Drop and create, as for any other change |

Where the engine has no rename statement for that kind of object, `apply` falls back to drop and create.

Renames are detected on every engine. Column renames are not: a renamed column shows up as one drop and one add.

## Before you apply

1. Read every `DESTRUCTIVE` and `changes type` line.
2. Generate the rollback (`-r`) at the same time and keep it with the forward script.
3. Apply with stop-on-error: `psql -v ON_ERROR_STOP=1`, `mysql` (stops by default), `sqlplus` with
   `WHENEVER SQLERROR EXIT FAILURE`, `sqlcmd -b`.
4. Extract the target again and diff: an empty result confirms it converged.
