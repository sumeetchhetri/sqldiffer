# sqldiffer website

The documentation site, built with [Docusaurus 3](https://docusaurus.io/). The pages themselves are the Markdown files
in [`../docs`](../docs/intro.md), read in place, so they also render on GitHub; this folder holds the home page, the
Downloads page, the theme and the build configuration.

```sh
npm ci
npm start        # http://localhost:3000/sqldiffer/ with live reload
npm run build    # static site in build/; fails on any broken link or anchor
npm test         # unit tests for the settings and download links
```

`.github/workflows/docs-site.yml` builds the site on every pull request that touches `docs/` or `website/`, and
deploys it to GitHub Pages on a push to `master` and on a release tag (enable Pages with source "GitHub Actions" in
the repository settings).

| Variable | Default | Effect |
|---|---|---|
| `SQLDIFFER_SITE_URL` | `https://sumeetchhetri.github.io` | Site origin (deploys use the URL Pages reports) |
| `SQLDIFFER_SITE_BASE` | `/sqldiffer/` | Base path; set but empty for `/` (custom domain) |
| `SQLDIFFER_REPO_URL` | `https://github.com/sumeetchhetri/sqldiffer` | Source, edit and download links |
| `SQLDIFFER_RELEASE_VERSION` | unset: links to the latest release | The `X.Y` release (e.g. `2.0`; pre-2.0 `X.Y.Z` tags also accepted) the Downloads page names; the workflow sets the newest tag |

Writing docs: one page per file under `docs/`, ordered by `sidebar_position` in its front matter. Link to other pages
with relative `.md` paths and to repository files with full GitHub URLs; the build fails on anything it cannot
resolve.
