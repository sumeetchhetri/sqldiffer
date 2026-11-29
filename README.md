<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="website/static/img/sqldiffer-logo-dark.svg">
    <img src="website/static/img/sqldiffer-logo.svg" alt="sqldiffer" width="260" height="64">
  </picture>
</p>

# sqldiffer — database schema compare and diff

[![E2E convergence](https://github.com/sumeetchhetri/sqldiffer/actions/workflows/e2e.yml/badge.svg)](https://github.com/sumeetchhetri/sqldiffer/actions/workflows/e2e.yml)
[![Docs](https://github.com/sumeetchhetri/sqldiffer/actions/workflows/docs-site.yml/badge.svg)](https://github.com/sumeetchhetri/sqldiffer/actions/workflows/docs-site.yml)

**Compare two database schemas and get the SQL that turns one into the other, plus the script that undoes it.**
PostgreSQL, MySQL, MariaDB, Oracle and SQL Server. Two small Go binaries, no server, no agent.

- **`schema_gen`** saves a database's structure to a schema file.
- **`diff_gen`** compares two schema files and writes the diff script, and with `-r` the rollback script.
- **Every engine is tested by convergence:** the diff is applied to a real server, the re-diff must be empty and the
  native schema dumps must match; then the rollback must restore the original.

Documentation: **[sumeetchhetri.github.io/sqldiffer](https://sumeetchhetri.github.io/sqldiffer/)** (sources in
[`docs/`](docs/intro.md)).

- [Capabilities](#capabilities) · [Install](#install) · [Quick start](#quick-start)
- [Reading a diff](#reading-a-diff) · [Commands](#commands) · [Exit codes and CI](#exit-codes-and-ci)
- [Engine support](#engine-support) · [Documentation](#documentation) · [Developing sqldiffer](#developing-sqldiffer)

## Capabilities

### What is compared
- Tables and columns (type, nullability, default), primary keys, unique, check and foreign-key constraints, indexes,
  views, triggers, sequences, stored procedures and functions (Oracle: and packages).
- **PostgreSQL** also: extensions, enum/domain/composite types, materialized views and their indexes, identity and
  stored generated columns, declarative partitions, procedures, comments, row-level security and policies, sequence
  `OWNED BY`. Objects that belong to an extension are left to it.
- Not compared: data, grants, users and roles, storage settings.

### Safe-to-review output
- **Summary line** at the top: `-- sqldiffer: 9 statements (1 CREATE, 7 ALTER, 1 DROP); 2 destructive, 1 renamed`.
- **Flagged statements:** every drop that loses data is preceded by `-- sqldiffer: DESTRUCTIVE: …`, every column type
  change by `… (may fail or truncate data)`. They stay executable, so the script still converges.
- **Renames, not drop + create:** an index or constraint with the same definition and another name is renamed in place
  (`--renames=apply`, the default), noted only (`report`) or dropped and created (`ignore`).
- **Transactional on PostgreSQL:** the script is wrapped in `BEGIN;` … `COMMIT;` (`--no-transaction` to turn off).
- **Rollback:** `-r` writes the reverse script from the same two files.
- **Deterministic:** objects are sorted, so the same two files always give the same script.

### Statement order
Statements are emitted in dependency phases: sequences and types; blocking drops (triggers, views over changed
columns, foreign keys, constraints, indexes); renames; tables, partitions and views; routines; triggers; then new
indexes, constraints and foreign keys last. One file (`-n`) or one file per phase.

### Several schemas
- `schema_gen --schemas=all` or `--schemas=a,b,c` (PostgreSQL, MySQL/MariaDB) extracts several schemas into one file.
- Schemas only in the source are created, schemas only in the target dropped last; each phase runs for every schema
  before the next, so cross-schema foreign keys and views resolve.
- `diff_gen --schema-map app=app_stg` diffs schemas whose names differ, rewriting qualified references too.

### Scripting and CI
- `--exit-code`: 1 when there are differences, 0 when none, 2 on error.
- `SQLDIFFER_PASSWORD` instead of `-w`, so passwords stay out of shell history and process lists.
- Schema files carry the engine and a format version; mismatched files are refused rather than misread.

## Install

Download the zip for your platform from [Releases](https://github.com/sumeetchhetri/sqldiffer/releases/latest) and
put `schema_gen` and `diff_gen` on your `PATH`:

| Asset | Engines |
|---|---|
| `sqldiffer_<version>_<platform>.zip` | PostgreSQL, MySQL/MariaDB, SQL Server |
| `sqldiffer_<version>_withorcl_<platform>.zip` | The above plus Oracle; needs the Oracle Instant Client |

Platforms: `linux-x86_64`, `win`, `macosx_intel`, `macosx_arm`.

For the Oracle build, put the Instant Client on the library path:
```sh
export LD_LIBRARY_PATH=/path/to/instantclient_21_3     # Linux, macOS
set PATH=%PATH%;C:\path\to\instantclient_21_3          # Windows
```

**From source** (Go 1.21+): `make all`, or `make all_wo_orcl` for a build without Oracle (no cgo needed). See
[Developing sqldiffer](#developing-sqldiffer).

## Quick start

```sh
export SQLDIFFER_PASSWORD='...'
schema_gen -t postgres -i localhost -p 5432 -u postgres -n shop_dev  -f dev.pbf
schema_gen -t postgres -i localhost -p 5432 -u postgres -n shop_prod -f prod.pbf
diff_gen   -f dev.pbf -d prod.pbf -t postgres -m shop_prod -n -r -o release
# release.sql   brings shop_prod to shop_dev
# release_r.sql undoes release.sql

psql -d shop_prod -v ON_ERROR_STOP=1 -f release.sql
```

The other engines take the same options:

| Engine | `-t` | `-n` names | Schema extracted |
|---|---|---|---|
| PostgreSQL | `postgres` | the database | `-s` (default `public`), or `--schemas` |
| MySQL / MariaDB | `mysql` | the database | the database, or `--schemas` |
| Oracle | `oracle` | the service | the login user's |
| SQL Server | `sqlserver` | the database | the login's default schema |

## Reading a diff

Real output of the quick start, for a development database that widened `customer.email`, added `orders.status`, a
view and a foreign key, renamed an index, and no longer has `customer.legacy_code` or `audit_tmp`:

```sql
-- sqldiffer: 9 statements (1 CREATE, 7 ALTER, 1 DROP); 2 destructive, 1 renamed

BEGIN;

-- sqldiffer: RENAMED index orders_cust -> orders_customer_idx on orders (definition identical)
ALTER INDEX orders_cust RENAME TO orders_customer_idx;

-- sqldiffer: column customer.email changes type character varying(100) -> character varying(200) (may fail or truncate data)
ALTER TABLE customer ALTER COLUMN email TYPE character varying(200) USING email::character varying(200);

ALTER TABLE customer ALTER COLUMN email SET NOT NULL;

-- sqldiffer: DESTRUCTIVE: drops column customer.legacy_code and its data
ALTER TABLE customer DROP COLUMN legacy_code;

-- sqldiffer: column orders.total changes type numeric(10,2) -> numeric(12,2) (may fail or truncate data)
ALTER TABLE orders ALTER COLUMN total TYPE numeric(12,2) USING total::numeric(12,2);

ALTER TABLE orders ADD COLUMN status text DEFAULT 'new'::text;

-- sqldiffer: DESTRUCTIVE: drops table audit_tmp and all its data
DROP TABLE audit_tmp;

CREATE VIEW open_orders AS  SELECT id,
    total
   FROM orders
  WHERE (status = 'new'::text);

ALTER TABLE orders ADD CONSTRAINT orders_customer_id_fkey FOREIGN KEY (customer_id) REFERENCES customer(id);

COMMIT;
```

After applying it, extracting `shop_prod` again and diffing gives `-- sqldiffer: no differences`. Every marker is
listed in [Reading a diff](docs/reading-a-diff.md).

## Commands

### `schema_gen`

| Option | Meaning |
|---|---|
| `-t`, `--type` | `postgres`, `mysql`, `oracle`, `sqlserver` (required) |
| `-i`, `--host` / `-p`, `--port` | Server (required) |
| `-u`, `--user` | Login (required); on Oracle also the schema extracted |
| `-n`, `--name` | Database; Oracle service name (required) |
| `-w`, `--password` | Password, or set `SQLDIFFER_PASSWORD` |
| `-s`, `--sch-nam` | PostgreSQL schema (default `public`) |
| `-f`, `--fil-nam` | Output file (default `schema_<epoch-ms>.pbf`) |
| `--schemas` | `main` (default), `all`, or `a,b,c` (PostgreSQL, MySQL/MariaDB) |
| `--gen-proc` | Also write each routine to `generated-procs/<name>.sql` |

### `diff_gen`

| Option | Meaning |
|---|---|
| `-f`, `--src-scf` | Source schema file: the structure you want (required) |
| `-d`, `--tgt-scf` | Target schema file: the structure to change (required); missing file = empty database |
| `-t`, `--tgt-dbt` | Target engine (required); must match both files |
| `-m`, `--tgt-dbn` | Target database name (required) |
| `-s`, `--tgt-dbs` | Target schema name |
| `-o`, `--out-file` | Output prefix (default `diff_<epoch-ms>`) |
| `-n`, `--one-file` | One `<prefix>.sql` instead of one file per phase (`_db`, `_seq`, `_tab`, `_spc`, `_trg`, `_msc`) |
| `-r`, `--rdiff` | Also write the rollback (`<prefix>_r.sql`) |
| `--renames=apply\|report\|ignore` | Index/constraint renames (default `apply`) |
| `--no-transaction` | Do not wrap PostgreSQL output in `BEGIN`/`COMMIT` |
| `--exit-code` | Exit 1 when there are differences |
| `--schema-map src=tgt,…` | Map schema names in multi-schema files |
| `-p`, `--options` | Accepted for compatibility; no effect |

Full reference: [`schema_gen`](docs/reference/schema_gen.md), [`diff_gen`](docs/reference/diff_gen.md).

## Exit codes and CI

| Code | `schema_gen` | `diff_gen` |
|---|---|---|
| `0` | Schema file written | Diff written; with `--exit-code`, no differences |
| `1` | — | With `--exit-code`: differences found (diff still written) |
| `2` | Error | Error, including schema files from another engine or sqldiffer version |

A drift check that fails the job and keeps the diff:
```yaml
      - run: |
          bin/schema_gen -t postgres -i "$EXPECTED_HOST" -p 5432 -u ci -n app -f expected.pbf
          bin/schema_gen -t postgres -i "$ACTUAL_HOST"   -p 5432 -u ci -n app -f actual.pbf
          bin/diff_gen -f expected.pbf -d actual.pbf -t postgres -m app -n --exit-code -o drift
        env: { SQLDIFFER_PASSWORD: '${{ secrets.DB_PASSWORD }}' }
      - uses: actions/upload-artifact@v4
        if: always()
        with: { name: schema-drift, path: drift.sql }
```
More in [Run in CI](docs/run-in-ci.md).

## Engine support

| Engine | Versions in the CI matrix | Notes |
|---|---|---|
| PostgreSQL | 12, 16, 17 | Widest coverage; multi-schema; transactional scripts |
| MySQL | 8.0, 8.4 | Multi-schema (a schema is a database) |
| MariaDB | 10.11, 11.4 | As MySQL |
| Oracle | 23ai Free | `withorcl` build; login user's schema only |
| SQL Server | 2022 | Newest, not yet confirmed by a passing CI run; login's default schema only; no transaction wrap yet |

Known gaps per engine (MySQL generated columns, Oracle identity columns, SQL Server computed columns, a single
dependency graph across views and functions, column-rename detection, …) are listed in
[Engine support](docs/engines.md).

## Documentation

| Page | What it covers |
|---|---|
| [Getting started](docs/getting-started.md) | Install, a first diff, every engine |
| [How it works](docs/how-it-works.md) | Schema files, direction, statement order, files, transactions, the convergence test |
| [Reading a diff](docs/reading-a-diff.md) | Every `-- sqldiffer:` marker, renames, what to check before applying |
| [Multiple schemas](docs/multi-schema.md) | `--schemas`, `--schema-map` |
| [Engine support](docs/engines.md) | Versions, object coverage matrix, known gaps |
| [Run in CI](docs/run-in-ci.md) | Exit codes, drift checks, release scripts |
| [Building and testing](docs/building.md) | Builds with and without Oracle, Windows, protobuf, the e2e tests |
| Reference: [`schema_gen`](docs/reference/schema_gen.md), [`diff_gen`](docs/reference/diff_gen.md) | Every option, exit code and output file |

The same pages are published, with search, at
[sumeetchhetri.github.io/sqldiffer](https://sumeetchhetri.github.io/sqldiffer/) (built from [`website/`](website/)).

## Developing sqldiffer

```sh
make all                                       # bin/schema_gen, bin/diff_gen (with Oracle: needs cgo)
make all_wo_orcl                               # without Oracle
go vet ./... && go test ./...                  # unit tests
eval "$(test/env/up.sh postgres)" && BIN=./bin test/e2e.sh postgres   # convergence test in Docker
make deps                                      # regenerate protos/differ.pb.go after editing protos/differ.proto
```
- Engines for `test/env/up.sh` and `test/e2e.sh`: `postgres`, `mysql`, `mariadb` (run as `mysql`), `oracle`, `sqlserver`.
  `test/e2e_schemas.sh postgres|mysql` covers multi-schema files.
- A change to what `schema_gen` writes must bump `FormatVersion` in `common/common.go`.
- Windows cross-compile: `make ORCL_INSCL_PATH=… CROSS_CC=x86_64-w64-mingw32-gcc CROSS_CXX=x86_64-w64-mingw32-g++ win_version`.
- Docs site: `cd website && npm ci && npm start` (see [`website/README.md`](website/README.md)).
