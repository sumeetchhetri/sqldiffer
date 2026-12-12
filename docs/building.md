---
title: Building and testing
sidebar_position: 8
---

# Building and testing

## Build

Needs Go 1.21 or later.

```sh
git clone https://github.com/sumeetchhetri/sqldiffer.git
cd sqldiffer
make all                 # bin/schema_gen, bin/diff_gen
go install ./...         # or into $GOPATH/bin
```

Oracle support is in the default build. It uses cgo, so it needs a C compiler, and the binaries need the Oracle
Instant Client at run time. Without Oracle (no cgo, no Oracle client; `-t oracle` then exits with an error):

```sh
make all_wo_orcl
CGO_ENABLED=0 go build -tags nooracle -o bin/ ./schema_gen ./diff_gen
```

### Windows

Cross-compile from Linux with MinGW and the Windows Instant Client SDK:

```sh
make ORCL_INSCL_PATH=/path/to/instantclient_21_3_win \
     CROSS_CC=x86_64-w64-mingw32-gcc CROSS_CXX=x86_64-w64-mingw32-g++ win_version
# without Oracle:
make ORCL_INSCL_PATH=... CROSS_CC=... CROSS_CXX=... all_wo_orcl_wver
```

The [`Dockerfile`](https://github.com/sumeetchhetri/sqldiffer/blob/master/Dockerfile) builds all four Linux and
Windows variants in an Oracle Linux 9 image; the release workflow uses it.

### Protocol buffers

`protos/differ.pb.go` is generated and checked in. Regenerate it only after editing `protos/differ.proto` (needs
`protoc` and `protoc-gen-go`):

```sh
make deps
```

A change to what `schema_gen` writes must bump `FormatVersion` in `common/common.go`, so old schema files are refused
instead of misread.

## Test

Unit tests:

```sh
go vet ./...
go test ./...
```

Convergence tests run against a real server. `test/env/up.sh` starts one in Docker and prints the environment to
export; `test/e2e.sh` runs the [convergence steps](how-it-works.md#verified-by-convergence):

```sh
make all
eval "$(test/env/up.sh postgres)"     # or mysql, mariadb, oracle, sqlserver
BIN=./bin test/e2e.sh postgres
BIN=./bin test/e2e_schemas.sh postgres # multi-schema: postgres or mysql
test/env/up.sh down postgres
```

The engine adapters in `test/engines/` use the engine's own client: `psql` and `pg_dump`, `mysql` or `mariadb` on the
`PATH`; for Oracle, `sqlplus` inside the test container by default (`SQLPLUS` overrides it); for SQL Server, `sqlcmd`
(`SQLCMD` overrides it). Fixtures are `test/<engine>/src.sql` and `tgt.sql`; `expect.txt` lists lines the
forward diff must contain.

## CI

| Workflow | Runs |
|---|---|
| `ci-linux.yml`, `ci-macos.yml`, `ci-win.yml` | Build on each platform |
| `e2e.yml` | `go vet`, `go test`, and the convergence tests on PostgreSQL 12/16/17, MySQL 8.0/8.4, MariaDB 10.11/11.4, Oracle 23ai Free and SQL Server 2022 |
| `ci-release.yml` | On a version tag (`X.Y`, e.g. `2.0`): builds every platform and attaches the zips to the GitHub release |
| `docs-site.yml` | Builds this documentation site; deploys it to GitHub Pages from `master` |
