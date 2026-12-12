// Asset names are the ones .github/workflows/ci-release.yml attaches to every GitHub release (tag X.Y, e.g. 2.0).
export const PLATFORMS = [
  { id: 'linux-x86_64', label: 'Linux x86-64' },
  { id: 'win', label: 'Windows x64' },
  { id: 'macosx_arm', label: 'macOS Apple silicon' },
  { id: 'macosx_intel', label: 'macOS Intel' },
];

/** Download links for a release tag, or for the latest release when tag is null (names then carry <version>). */
export function assets(repoUrl, tag) {
  const releases = `${repoUrl}/releases`;
  const v = tag || '<version>';
  const href = (name) => (tag ? `${releases}/download/${tag}/${name}` : `${releases}/latest`);
  return {
    releases,
    release: tag ? `${releases}/tag/${tag}` : `${releases}/latest`,
    rows: PLATFORMS.map((p) => {
      const plain = `sqldiffer_${v}_${p.id}.zip`;
      const orcl = `sqldiffer_${v}_withorcl_${p.id}.zip`;
      return { ...p, plain: { name: plain, href: href(plain) }, orcl: { name: orcl, href: href(orcl) } };
    }),
  };
}
