// Site settings from the environment, with the GitHub Pages project-site defaults:
//   SQLDIFFER_SITE_URL         origin, default https://sumeetchhetri.github.io
//   SQLDIFFER_SITE_BASE        base path, default /sqldiffer/ (set but empty: /)
//   SQLDIFFER_REPO_URL         source links, default https://github.com/sumeetchhetri/sqldiffer
//   SQLDIFFER_RELEASE_VERSION  the release the Downloads page names; unset: links go to the latest release
export function siteEnv(env) {
  const siteUrl = (env.SQLDIFFER_SITE_URL || 'https://sumeetchhetri.github.io').replace(/\/+$/, '');
  let baseUrl = env.SQLDIFFER_SITE_BASE === undefined ? '/sqldiffer/' : env.SQLDIFFER_SITE_BASE;
  baseUrl = ('/' + baseUrl + '/').replace(/\/{2,}/g, '/');
  const repoUrl = (env.SQLDIFFER_REPO_URL || 'https://github.com/sumeetchhetri/sqldiffer').replace(/\/+$/, '');
  const release = (env.SQLDIFFER_RELEASE_VERSION || '').trim() || null;
  if (release && !/^\d+\.\d+(\.\d+)?$/.test(release)) {
    throw new Error(`SQLDIFFER_RELEASE_VERSION must be X.Y (or a pre-2.0 X.Y.Z), got "${release}"`);
  }
  return { siteUrl, baseUrl, repoUrl, release };
}
