---
title: Run in CI
sidebar_position: 7
---

# Run in CI

## Exit codes

| Code | `schema_gen` | `diff_gen` |
|---|---|---|
| `0` | Schema file written; also `--help` | Diff written. With `--exit-code`: no differences |
| `1` | — | With `--exit-code` only: differences were found (the diff is still written) |
| `2` | Bad arguments, no password, connection or query failure | Bad arguments, unreadable or mismatched schema files, write failure |

Without `--exit-code`, `diff_gen` exits 0 whether or not there are differences, so existing scripts run under
`set -e` keep working.

## Fail a job on schema drift

Compare a database with the schema your migrations should produce, and fail when they differ. The diff is kept as an
artifact so the job log shows what drifted.

```yaml
jobs:
  schema-drift:
    runs-on: ubuntu-latest
    steps:
      - name: Install sqldiffer
        run: |
          curl -fsSLo sqldiffer.zip \
            https://github.com/sumeetchhetri/sqldiffer/releases/download/${SQLDIFFER_VERSION}/sqldiffer_${SQLDIFFER_VERSION}_linux-x86_64.zip
          unzip -q sqldiffer.zip -d bin
        env: { SQLDIFFER_VERSION: '<version>' }
      - name: Extract
        env: { SQLDIFFER_PASSWORD: '${{ secrets.DB_PASSWORD }}' }
        run: |
          bin/schema_gen -t postgres -i "$EXPECTED_HOST" -p 5432 -u ci -n app -f expected.pbf
          bin/schema_gen -t postgres -i "$ACTUAL_HOST"   -p 5432 -u ci -n app -f actual.pbf
      - name: Diff (exit 1 on drift)
        run: bin/diff_gen -f expected.pbf -d actual.pbf -t postgres -m app -n --exit-code -o drift
      - uses: actions/upload-artifact@v4
        if: always()
        with: { name: schema-drift, path: drift.sql }
```

Replace `<version>` with a release tag such as `2.0` (releases are tagged `X.Y`). Pass the password through `SQLDIFFER_PASSWORD` from a secret rather than
`-w`, so it never appears in the process list or the log.

## Generate a release script

To ship a migration script with a release, diff the release candidate against production's schema file and keep
both directions:

```sh
diff_gen -f rc.pbf -d prod.pbf -t postgres -m app -n -r -o release-1.4
# release-1.4.sql, release-1.4_r.sql
```

Schema files are small and contain no data, so they can be archived with each release; diffing the archived file of
the last release against the new one shows what changed between them without any database. Keep in mind that a
schema file is tied to the sqldiffer version that wrote it (see
[schema files](how-it-works.md#schema-files)).

## Tips

- `grep -c -- '-- sqldiffer: DESTRUCTIVE' drift.sql` counts destructive statements, if a job should stop on those
  only.
- Diffs are deterministic: the same two files always produce the same script, so a script can be reviewed in a pull
  request and regenerated in the pipeline.
