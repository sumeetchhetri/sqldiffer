---
title: diff_gen
sidebar_position: 2
---

# `diff_gen`

Compares two schema files and writes the SQL that makes the target match the source.

```
diff_gen -f <source.pbf> -d <target.pbf> -t <engine> -m <target database> [options]
```

| Option | Required | Meaning |
|---|---|---|
| `-f`, `--src-scf` | yes | Source schema file: the structure you want |
| `-d`, `--tgt-scf` | yes | Target schema file: the structure the script changes. If the file does not exist, the target is treated as an empty database (with a warning) |
| `-t`, `--tgt-dbt` | yes | `postgres`, `mysql`, `oracle` or `sqlserver`; must match both files |
| `-m`, `--tgt-dbn` | yes | Target database name |
| `-s`, `--tgt-dbs` | no | Target schema name. A prefix naming it is stripped from routine and trigger-function definitions |
| `-o`, `--out-file` | no | Output file prefix (default `diff_<epoch-ms>`) |
| `-n`, `--one-file` | no | Write one file, `<prefix>.sql`, instead of one per phase (see [One file or several](../how-it-works.md#one-file-or-several)) |
| `-r`, `--rdiff` | no | Also write the rollback script, `<prefix>_r.sql` (or `<prefix>_<phase>_r.sql`) |
| `--renames` | no | Index/constraint with the same definition and another name: `apply` (rename, default), `report` (note only) or `ignore` (drop and create). See [Renames](../reading-a-diff.md#renames) |
| `--no-transaction` | no | Do not wrap PostgreSQL output in `BEGIN;` / `COMMIT;` |
| `--exit-code` | no | Exit 1 when there are differences, 0 when there are none |
| `--schema-map` | no | Multi-schema files: `source=target` schema pairs, comma-separated, e.g. `app=app_stg`. See [Multiple schemas](../multi-schema.md#mapping-schema-names---schema-map) |
| `-p`, `--options` | no | Accepted for compatibility; currently has no effect |
| `-h`, `--help` | | Show the options |

## Exit codes

| Code | Meaning |
|---|---|
| `0` | Diff written. With `--exit-code`: no differences |
| `1` | With `--exit-code` only: differences found; the diff is written |
| `2` | Bad or missing option, schema file unreadable, from another engine or another sqldiffer version, invalid `--schema-map`, or output not writable |

## Output files

| Options | Files |
|---|---|
| `-n -o release` | `release.sql` |
| `-n -r -o release` | `release.sql`, `release_r.sql` |
| `-o release` | `release_db.sql`, `release_seq.sql`, `release_tab.sql`, `release_spc.sql`, `release_trg.sql`, `release_msc.sql` (only the non-empty ones) |
| `-r -o release` | the above, plus `release_db_r.sql`, … |

Existing files with the same names are replaced, and per-phase files left over from an earlier run are removed.
