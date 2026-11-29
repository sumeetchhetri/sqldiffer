---
title: Getting started
sidebar_position: 2
---

# Getting started

## Install

Download the zip for your platform from the
[latest release](https://github.com/sumeetchhetri/sqldiffer/releases/latest) and put `schema_gen` and `diff_gen` on
your `PATH`. Each release has two builds per platform:

| Asset | Engines | Needs |
|---|---|---|
| `sqldiffer_<version>_<platform>.zip` | PostgreSQL, MySQL/MariaDB, SQL Server | nothing else |
| `sqldiffer_<version>_withorcl_<platform>.zip` | the above, plus Oracle | the Oracle Instant Client libraries |

Platforms: `linux-x86_64`, `win`, `macosx_intel`, `macosx_arm`.

For the Oracle build, put the Instant Client directory on the library path:

```sh
export LD_LIBRARY_PATH=/path/to/instantclient_21_3      # Linux and macOS
```
```bat
set PATH=%PATH%;C:\path\to\instantclient_21_3
```

The build without Oracle exits with `This binary was built without Oracle support (-tags nooracle)` when given
`-t oracle`.

With Go 1.21 or later you can also build from source; see [Building](building.md).

## A first diff

Extract the schema you want (the **source**) and the schema you want to change (the **target**). The password comes
from `-w` or, to keep it out of the shell history, from `SQLDIFFER_PASSWORD`:

```sh
export SQLDIFFER_PASSWORD='...'
schema_gen -t postgres -i localhost -p 5432 -u postgres -n shop_dev  -f dev.pbf
schema_gen -t postgres -i localhost -p 5432 -u postgres -n shop_prod -f prod.pbf
```

Compare them. `-m` names the target database, `-n` writes one file, `-r` adds the rollback script and `-o` sets the
file name prefix:

```sh
diff_gen -f dev.pbf -d prod.pbf -t postgres -m shop_prod -n -r -o release
```

This writes `release.sql` (brings `shop_prod` to `shop_dev`) and `release_r.sql` (undoes `release.sql`). Read the
script, then apply it with your usual client, stopping at the first error:

```sh
psql -h localhost -U postgres -d shop_prod -v ON_ERROR_STOP=1 -f release.sql
```

Extract the target again and diff: once the script has applied, the result is empty.

```sh
schema_gen -t postgres -i localhost -p 5432 -u postgres -n shop_prod -f prod.pbf
diff_gen -f dev.pbf -d prod.pbf -t postgres -m shop_prod -n -o check
cat check.sql
# -- sqldiffer: no differences
```

## The same for the other engines

```sh
# MySQL / MariaDB: -n is the database
schema_gen -t mysql -i host1 -p 3306 -u user -n db1 -f src.pbf
schema_gen -t mysql -i host2 -p 3306 -u user -n db2 -f tgt.pbf
diff_gen -f src.pbf -d tgt.pbf -t mysql -m db2 -n -o diff

# Oracle: -n is the service name; the schema is the login user's
schema_gen -t oracle -i host1 -p 1521 -u app1 -n orcl -f src.pbf
schema_gen -t oracle -i host2 -p 1521 -u app2 -n orcl -f tgt.pbf
diff_gen -f src.pbf -d tgt.pbf -t oracle -m orcl -n -o diff

# SQL Server: the schema is the login's default schema
schema_gen -t sqlserver -i host1 -p 1433 -u user -n db1 -f src.pbf
schema_gen -t sqlserver -i host2 -p 1433 -u user -n db2 -f tgt.pbf
diff_gen -f src.pbf -d tgt.pbf -t sqlserver -m db2 -n -o diff
```

Both schema files must come from the same engine and the same sqldiffer version; `diff_gen` refuses anything else
(see [How it works](how-it-works.md#schema-files)).

## Next

- [Reading a diff](reading-a-diff.md): what to check before applying.
- [Multiple schemas](multi-schema.md): `--schemas=all` and `--schema-map`.
- [Run in CI](run-in-ci.md): `--exit-code` for drift checks.
