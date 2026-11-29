---
title: schema_gen
sidebar_position: 1
---

# `schema_gen`

Connects to a database and writes its structure to a schema file.

```
schema_gen -t <engine> -i <host> -p <port> -u <user> -n <database> [-w <password>] [options]
```

| Option | Required | Meaning |
|---|---|---|
| `-t`, `--type` | yes | `postgres`, `mysql` (also MariaDB), `oracle` or `sqlserver` |
| `-i`, `--host` | yes | Server host |
| `-p`, `--port` | yes | Server port |
| `-u`, `--user` | yes | Login user. On Oracle this is also the schema extracted |
| `-n`, `--name` | yes | Database name; the service name on Oracle |
| `-w`, `--password` | yes, or `SQLDIFFER_PASSWORD` | Password. The environment variable keeps it out of the shell history and process list |
| `-s`, `--sch-nam` | no | PostgreSQL schema to extract (default `public`) |
| `-f`, `--fil-nam` | no | Output file (default `schema_<epoch-ms>.pbf`) |
| `--schemas` | no | `main` (default), `all`, or a comma-separated list. `all` and lists: PostgreSQL and MySQL/MariaDB only. See [Multiple schemas](../multi-schema.md) |
| `--gen-proc` | no | Also write each stored procedure and function to `generated-procs/<name>.sql` (`<name>_1.sql`, … for overloads) |
| `-h`, `--help` | | Show the options |

Progress (object counts and query times) goes to standard output; errors go to standard error.

## Exit codes

| Code | Meaning |
|---|---|
| `0` | Schema file written, or `--help` |
| `2` | Bad or missing option, no password, connection or catalog query failed, file not writable, or `-t oracle` on a build without Oracle |

## Examples

```sh
export SQLDIFFER_PASSWORD='...'
schema_gen -t postgres  -i db1 -p 5432 -u app -n shop                    -f shop.pbf
schema_gen -t postgres  -i db1 -p 5432 -u app -n shop -s billing         -f billing.pbf
schema_gen -t postgres  -i db1 -p 5432 -u app -n shop --schemas=all      -f shop-all.pbf
schema_gen -t mysql     -i db1 -p 3306 -u app -n shop                    -f shop.pbf
schema_gen -t mysql     -i db1 -p 3306 -u app -n shop --schemas=shop,crm -f two.pbf
schema_gen -t oracle    -i db1 -p 1521 -u app -n orclpdb1                -f app.pbf
schema_gen -t sqlserver -i db1 -p 1433 -u app -n shop                    -f shop.pbf
```
