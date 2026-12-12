import { test } from 'node:test';
import assert from 'node:assert/strict';
import { siteEnv } from '../plugins/site-env.mjs';
import { assets } from '../src/components/assets.js';

test('siteEnv defaults to the GitHub Pages project site', () => {
  assert.deepEqual(siteEnv({}), {
    siteUrl: 'https://sumeetchhetri.github.io',
    baseUrl: '/sqldiffer/',
    repoUrl: 'https://github.com/sumeetchhetri/sqldiffer',
    release: null,
  });
});

test('siteEnv normalises the base path and accepts an empty one', () => {
  assert.equal(siteEnv({ SQLDIFFER_SITE_BASE: 'docs' }).baseUrl, '/docs/');
  assert.equal(siteEnv({ SQLDIFFER_SITE_BASE: '/x//' }).baseUrl, '/x/');
  assert.equal(siteEnv({ SQLDIFFER_SITE_BASE: '' }).baseUrl, '/');
  assert.equal(siteEnv({ SQLDIFFER_SITE_URL: 'https://sqldiffer.dev/' }).siteUrl, 'https://sqldiffer.dev');
});

test('siteEnv accepts X.Y releases (and older X.Y.Z ones) and rejects anything else', () => {
  assert.equal(siteEnv({ SQLDIFFER_RELEASE_VERSION: '2.0' }).release, '2.0');
  assert.equal(siteEnv({ SQLDIFFER_RELEASE_VERSION: '1.0.4' }).release, '1.0.4');
  assert.throws(() => siteEnv({ SQLDIFFER_RELEASE_VERSION: 'v2.0' }));
  assert.throws(() => siteEnv({ SQLDIFFER_RELEASE_VERSION: '2' }));
  assert.throws(() => siteEnv({ SQLDIFFER_RELEASE_VERSION: 'release-20250213112356' }));
});

test('assets match the names ci-release.yml uploads', () => {
  const a = assets('https://github.com/o/r', '2.0');
  const linux = a.rows.find((r) => r.id === 'linux-x86_64');
  assert.equal(linux.plain.href, 'https://github.com/o/r/releases/download/2.0/sqldiffer_2.0_linux-x86_64.zip');
  assert.equal(linux.orcl.name, 'sqldiffer_2.0_withorcl_linux-x86_64.zip');
  assert.deepEqual(a.rows.map((r) => r.id), ['linux-x86_64', 'win', 'macosx_arm', 'macosx_intel']);
});

test('assets without a tag point at the latest release', () => {
  const a = assets('https://github.com/o/r', null);
  assert.equal(a.rows[0].plain.href, 'https://github.com/o/r/releases/latest');
  assert.equal(a.rows[0].plain.name, 'sqldiffer_<version>_linux-x86_64.zip');
});
