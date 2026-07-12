#!/usr/bin/env python3
"""Pack a sqldiffer checkout into one archive so work can resume in a new session.

Contents:
  repo.bundle        full git history (all branches/tags)
  uncommitted.patch  staged + unstaged changes to tracked files (if any)
  untracked/         untracked, non-ignored files (if any; .DS_Store and archives skipped)
  extra/             files passed with --extra (e.g. the plan, notes)
  HANDOFF.md         branch, HEAD, recent commits, status and restore steps

Usage:
  python3 pack.py                      # run inside the repo -> sqldiffer-handoff-<timestamp>.tar.gz
  python3 pack.py -r ~/src/sqldiffer -o handoff.zip --extra ../deltas/sqldiffer-plan.md
"""
import argparse
import datetime
import os
import shutil
import subprocess
import sys
import tarfile
import tempfile
import zipfile

SKIP_UNTRACKED = (".DS_Store", ".pbf", ".zip", ".tar", ".tar.gz", ".tgz", ".bundle")


def git(repo, *args, binary=False):
    out = subprocess.run(["git", "-C", repo, *args], check=True, capture_output=True)
    return out.stdout if binary else out.stdout.decode()


def main():
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("-r", "--repo", default=".", help="path to the sqldiffer checkout (default: .)")
    ap.add_argument("-o", "--out", help="output .tar.gz or .zip (default: sqldiffer-handoff-<timestamp>.tar.gz)")
    ap.add_argument("--extra", nargs="*", default=[], help="extra files to include under extra/")
    a = ap.parse_args()

    try:
        repo = git(a.repo, "rev-parse", "--show-toplevel").strip()
    except (subprocess.CalledProcessError, FileNotFoundError):
        sys.exit(f"error: {a.repo} is not a git repository (or git is not installed)")
    stamp = datetime.datetime.now().strftime("%Y%m%d-%H%M%S")
    out = os.path.abspath(a.out or f"sqldiffer-handoff-{stamp}.tar.gz")
    for x in a.extra:
        if not os.path.isfile(x):
            sys.exit(f"error: --extra file not found: {x}")

    with tempfile.TemporaryDirectory() as tmp:
        root = os.path.join(tmp, "sqldiffer-handoff")
        os.makedirs(root)

        git(repo, "bundle", "create", os.path.join(root, "repo.bundle"), "--all")

        patch = git(repo, "diff", "HEAD", "--binary", binary=True)
        if patch:
            with open(os.path.join(root, "uncommitted.patch"), "wb") as f:
                f.write(patch)

        untracked = [p for p in git(repo, "ls-files", "--others", "--exclude-standard", "-z").split("\0")
                     if p and not p.endswith(SKIP_UNTRACKED) and os.path.isfile(os.path.join(repo, p))]
        for p in untracked:
            dst = os.path.join(root, "untracked", p)
            os.makedirs(os.path.dirname(dst), exist_ok=True)
            shutil.copy2(os.path.join(repo, p), dst)

        for x in a.extra:
            os.makedirs(os.path.join(root, "extra"), exist_ok=True)
            shutil.copy2(x, os.path.join(root, "extra", os.path.basename(x)))

        branch = git(repo, "rev-parse", "--abbrev-ref", "HEAD").strip()
        head = git(repo, "rev-parse", "HEAD").strip()
        log = git(repo, "log", "--oneline", "-15")
        status = git(repo, "status", "--short") or "(clean)\n"
        restore = [f"git clone -b {branch} repo.bundle sqldiffer && cd sqldiffer"]
        if patch:
            restore.append("git apply --index ../uncommitted.patch")
        if untracked:
            restore.append("cp -R ../untracked/. .")
        with open(os.path.join(root, "HANDOFF.md"), "w") as f:
            f.write(f"""# sqldiffer handoff ({stamp})

Branch: {branch}
HEAD:   {head}

## Restore (inside the unpacked sqldiffer-handoff/ directory)
```
{chr(10).join(restore)}
```

## Recent commits
```
{log}```

## Working tree at pack time
```
{status}```

Uncommitted changes: {"uncommitted.patch" if patch else "none"}
Untracked files: {len(untracked)}{" (in untracked/)" if untracked else ""}
Extra files: {", ".join(os.path.basename(x) for x in a.extra) or "none"}

## Resuming
The fix plan and status (P0-P10) are in the claude.ai project "sqldiffer" as claude/sqldiffer-plan.md.
Remaining at pack time: P5 follow-up from CI, P7 schema scope, P9 PostgreSQL coverage, P10 refactor.
Patches are applied with: git apply --index <patch> && git commit -m "<msg>"
""")

        if out.endswith(".zip"):
            with zipfile.ZipFile(out, "w", zipfile.ZIP_DEFLATED) as z:
                for d, _, files in os.walk(root):
                    for fn in files:
                        full = os.path.join(d, fn)
                        z.write(full, os.path.relpath(full, tmp))
        else:
            with tarfile.open(out, "w:gz") as t:
                t.add(root, arcname="sqldiffer-handoff")

    print(f"wrote {out} ({os.path.getsize(out) // 1024} KiB): branch {branch} @ {head[:9]}, "
          f"uncommitted={'yes' if patch else 'no'}, untracked={len(untracked)}")


if __name__ == "__main__":
    main()
