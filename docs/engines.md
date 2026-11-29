---
title: Engine support
sidebar_position: 6
---

# Engine support

## Versions tested

The [convergence test](how-it-works.md#verified-by-convergence) runs in CI (`.github/workflows/e2e.yml`) against a
real server of each version below.

| Engine | `-t` | Versions in CI | Notes |
|---|---|---|---|
| PostgreSQL | `postgres` | 12, 16, 17 | Also multi-schema (`test/e2e_schemas.sh`) |
| MySQL | `mysql` | 8.0, 8.4 | Also multi-schema |
| MariaDB | `mysql` | 10.11, 11.4 | Also multi-schema |
| Oracle | `oracle` | 23ai Free | Needs the build with Oracle and the Instant Client |
| SQL Server | `sqlserver` | 2022 | Newest support, not yet confirmed by a passing CI run; see the limits below |

## What is compared

| Object | PostgreSQL | MySQL / MariaDB | Oracle | SQL Server |
|---|---|---|---|---|
| Tables and columns (type, nullability, default) | ✅ | ✅ | ✅ | ✅ |
| Primary keys, unique and check constraints | ✅ | ✅ | ✅ | ✅ |
| Foreign keys | ✅ | ✅ (also into other databases) | ✅ | ✅ |
| Indexes | ✅ | ✅ | ✅ | ✅ |
| Index / constraint renames | ✅ | ✅ | ✅ | ✅ |
| Views | ✅ incl. materialized views and their indexes | ✅ | ✅ | ✅ |
| Triggers | ✅ incl. trigger functions | ✅ | ✅ | ✅ |
| Sequences | ✅ incl. `OWNED BY` | — | ✅ | ✅ |
| Routines | functions and procedures | functions and procedures | functions, procedures, packages | functions and procedures |
| Identity columns | ✅ | n/a | — | detected, not altered |
| Generated columns | ✅ stored | — | — | — |
| Partitioning | ✅ declarative; key changes reported only | — | — | — |
| Types | ✅ enums, domains, composites | n/a | — | — |
| Extensions | ✅ (version differences ignored) | n/a | n/a | n/a |
| Comments | ✅ tables, views, sequences, columns, routines, types | — | — | — |
| Row-level security and policies | ✅ | n/a | — | — |
| Several schemas in one file | ✅ | ✅ | — | — |

✅ supported · — not supported yet · n/a the engine has no such object

## PostgreSQL

- The script runs in one transaction (`--no-transaction` to turn off).
- Routines whose signature is unchanged are updated with `CREATE OR REPLACE`; views over a column whose type
  changes are dropped and recreated around the `ALTER COLUMN … TYPE`.
- Enum values are added with `ALTER TYPE … ADD VALUE` when only new labels appear. Enums that lose or reorder labels,
  and changed domains or composite types, are rebuilt: the old type is renamed aside, the new one created, columns
  converted through `text`, and the old type dropped at the end. Views or routines using those columns block this.
- Objects that belong to an extension (its functions, types, schemas) are left to the extension.
- Known gaps: column comments are lost when a generated column is rebuilt; generated → plain column uses
  `DROP EXPRESSION`, which needs PostgreSQL 13+.

## MySQL and MariaDB

- DDL commits implicitly: there is no transaction around the script.
- Known gaps: generated (virtual or stored) columns, expression indexes (MySQL 8), a function and a procedure with
  the same name collide, and CHECK constraints are matched by name only (MariaDB allows one CHECK name on two
  tables).

## Oracle

- Needs the release build `withorcl`, or a source build without `-tags nooracle`, plus the Oracle Instant Client at
  run time.
- Extracts the login user's schema (`USER_*` views); `-n` is the service name.
- Engine-generated names (`SYS_C…`) on both sides for the same definition are left as they are.
- Known gaps: identity columns, disabled triggers (the `ALTER TRIGGER … DISABLE` state is lost), views longer than a
  `LONG` fetch, several schemas per file.

## SQL Server

SQL Server support is the newest. Its queries and output were checked against the T-SQL grammar, and its convergence
test is in the CI matrix (SQL Server 2022); check that the latest run passed before relying on it.

- Extracts the login's default schema only.
- The script is not wrapped in a transaction yet.
- Known gaps: adding a `NOT NULL` column to a non-empty table fails (its default constraint is added afterwards);
  computed columns and columnstore, XML and spatial indexes are not handled; identity changes are reported, not
  applied.

## Not compared

Data, grants and privileges, users and roles, tablespaces and storage parameters, and server settings.
