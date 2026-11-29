import React from 'react';
import Link from '@docusaurus/Link';
import Layout from '@theme/Layout';
import CodeBlock from '@theme/CodeBlock';
import useDocusaurusContext from '@docusaurus/useDocusaurusContext';
import { assets } from '../components/assets';

export default function Downloads() {
  const { siteConfig } = useDocusaurusContext();
  const { repoUrl, release } = siteConfig.customFields;
  const a = assets(repoUrl, release);
  const title = release ? `Download sqldiffer ${release}` : 'Download sqldiffer';
  return (
    <Layout title="Downloads" description="Download sqldiffer: schema_gen and diff_gen for Linux, Windows and macOS">
      <main className="container margin-vert--lg">
        <h1>{title}</h1>
        <p>
          Each zip holds the two binaries, <code>schema_gen</code> and <code>diff_gen</code>. Unzip it and put them on
          your <code>PATH</code>. Pick the <strong>with Oracle</strong> build only if you diff Oracle databases: it
          needs the Oracle Instant Client libraries at run time. The standard build covers PostgreSQL, MySQL, MariaDB
          and SQL Server with nothing else to install.
        </p>

        <h2 id="assets">{release ? `Release assets (${release})` : 'Release assets'}</h2>
        <table>
          <thead>
            <tr>
              <th>Platform</th>
              <th>Standard</th>
              <th>With Oracle</th>
            </tr>
          </thead>
          <tbody>
            {a.rows.map((r) => (
              <tr key={r.id}>
                <td>{r.label}</td>
                <td>
                  <a href={r.plain.href}>{r.plain.name}</a>
                </td>
                <td>
                  <a href={r.orcl.href}>{r.orcl.name}</a>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
        <p>
          Release notes and every earlier version: <a href={a.release}>{release ? `${release} on GitHub` : 'latest release'}</a> ·{' '}
          <a href={a.releases}>all releases</a>.
        </p>

        <h2 id="oracle">Oracle Instant Client</h2>
        <p>For the with-Oracle build, put the Instant Client directory on the library path:</p>
        <CodeBlock language="bash">{`export LD_LIBRARY_PATH=/path/to/instantclient_21_3   # Linux, macOS`}</CodeBlock>
        <CodeBlock language="batch">{`set PATH=%PATH%;C:\\path\\to\\instantclient_21_3`}</CodeBlock>

        <h2 id="source">From source</h2>
        <p>Needs Go 1.21 or later; the Oracle build also needs cgo and a C compiler.</p>
        <CodeBlock language="bash">{`git clone ${repoUrl}.git
cd sqldiffer
make all            # with Oracle
make all_wo_orcl    # without Oracle`}</CodeBlock>
        <p>
          The binaries are then in <code>bin/</code>. More in <Link to="/docs/building">Building and testing</Link>.
        </p>
      </main>
    </Layout>
  );
}
