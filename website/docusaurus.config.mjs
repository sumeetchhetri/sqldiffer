// sqldiffer website (Docusaurus 3). Docs are read in place from ../docs, so the pages render on GitHub as well.
// Site URL, base path, repository and release come from the environment (plugins/site-env.mjs).
// No analytics, no third-party scripts or fonts: search is local (@easyops-cn/docusaurus-search-local).
import { themes as prismThemes } from 'prism-react-renderer';
import { siteEnv } from './plugins/site-env.mjs';

const { siteUrl, baseUrl, repoUrl, release } = siteEnv(process.env);
const branch = 'master';

/** @type {import('@docusaurus/types').Config} */
const config = {
  title: 'sqldiffer',
  tagline: 'Compare database schemas and get the SQL that turns one into the other',
  headTags: [
    { tagName: 'link', attributes: { rel: 'icon', href: `${baseUrl}img/favicon.svg`, type: 'image/svg+xml' } },
    { tagName: 'meta', attributes: { name: 'theme-color', content: '#111827' } },
  ],
  url: siteUrl,
  baseUrl,
  trailingSlash: false,
  organizationName: 'sumeetchhetri',
  projectName: 'sqldiffer',

  onBrokenLinks: 'throw',
  onBrokenAnchors: 'throw',
  onDuplicateRoutes: 'throw',
  markdown: {
    format: 'detect', // .md is CommonMark (GitHub-renderable), .mdx is MDX
    hooks: { onBrokenMarkdownLinks: 'throw', onBrokenMarkdownImages: 'throw' },
  },
  i18n: { defaultLocale: 'en', locales: ['en'] },

  customFields: { repoUrl, release, branch },

  plugins: [
    [
      '@docusaurus/plugin-content-docs',
      {
        path: '../docs',
        routeBasePath: 'docs',
        sidebarPath: './sidebars.mjs',
        exclude: ['**/_*.{js,jsx,ts,tsx,md,mdx}', '**/_*/**'],
        editUrl: ({ docPath }) => `${repoUrl}/edit/${branch}/docs/${docPath}`,
      },
    ],
    '@docusaurus/plugin-content-pages',
    '@docusaurus/plugin-sitemap',
  ],

  themes: [
    ['@docusaurus/theme-classic', { customCss: './src/css/custom.css' }],
    [
      '@easyops-cn/docusaurus-search-local',
      {
        hashed: true,
        indexDocs: true,
        indexBlog: false,
        indexPages: true,
        docsRouteBasePath: 'docs',
        docsDir: '../docs',
        language: ['en'],
        highlightSearchTermsOnTargetPage: true,
      },
    ],
  ],

  themeConfig: {
    colorMode: { defaultMode: 'light', respectPrefersColorScheme: true },
    navbar: {
      logo: {
        alt: 'sqldiffer',
        src: 'img/sqldiffer-logo.svg',
        srcDark: 'img/sqldiffer-logo-dark.svg',
        width: 130,
        height: 32,
      },
      items: [
        { type: 'docSidebar', sidebarId: 'docs', position: 'left', label: 'Docs' },
        { to: '/downloads', label: 'Downloads', position: 'left' },
        { href: `${repoUrl}/releases`, label: 'Releases', position: 'left' },
        { href: repoUrl, label: 'GitHub', position: 'right' },
      ],
    },
    footer: {
      style: 'dark',
      links: [
        {
          title: 'Use',
          items: [
            { label: 'Getting started', to: '/docs/getting-started' },
            { label: 'Downloads', to: '/downloads' },
          ],
        },
        {
          title: 'Project',
          items: [
            { label: 'Source', href: repoUrl },
            { label: 'Issues', href: repoUrl + '/issues' },
            { label: 'Releases', href: repoUrl + '/releases' },
          ],
        },
      ],
      copyright: `Copyright © ${new Date().getFullYear()} Sumeet Chhetri.`,
    },
    prism: {
      theme: prismThemes.github,
      darkTheme: prismThemes.dracula,
      additionalLanguages: ['bash', 'sql', 'powershell', 'batch', 'yaml'],
    },
  },
};

export default config;
