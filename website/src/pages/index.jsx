import React from 'react';
import Link from '@docusaurus/Link';
import Layout from '@theme/Layout';
import CodeBlock from '@theme/CodeBlock';
import ThemedImage from '@theme/ThemedImage';
import useBaseUrl from '@docusaurus/useBaseUrl';
import useDocusaurusContext from '@docusaurus/useDocusaurusContext';
import styles from './index.module.css';

const COMMANDS = `export SQLDIFFER_PASSWORD='...'
schema_gen -t postgres -i localhost -p 5432 -u postgres -n shop_dev  -f dev.pbf
schema_gen -t postgres -i localhost -p 5432 -u postgres -n shop_prod -f prod.pbf
diff_gen   -f dev.pbf -d prod.pbf -t postgres -m shop_prod -n -r -o release`;

// Real diff_gen output (PostgreSQL 16) for the fixture described on the page; also in README.md.
const DIFF = `-- sqldiffer: 9 statements (1 CREATE, 7 ALTER, 1 DROP); 2 destructive, 1 renamed

BEGIN;

-- sqldiffer: RENAMED index orders_cust -> orders_customer_idx on orders (definition identical)
ALTER INDEX orders_cust RENAME TO orders_customer_idx;

-- sqldiffer: column customer.email changes type character varying(100) -> character varying(200) (may fail or truncate data)
ALTER TABLE customer ALTER COLUMN email TYPE character varying(200) USING email::character varying(200);

ALTER TABLE customer ALTER COLUMN email SET NOT NULL;

-- sqldiffer: DESTRUCTIVE: drops column customer.legacy_code and its data
ALTER TABLE customer DROP COLUMN legacy_code;

-- sqldiffer: column orders.total changes type numeric(10,2) -> numeric(12,2) (may fail or truncate data)
ALTER TABLE orders ALTER COLUMN total TYPE numeric(12,2) USING total::numeric(12,2);

ALTER TABLE orders ADD COLUMN status text DEFAULT 'new'::text;

-- sqldiffer: DESTRUCTIVE: drops table audit_tmp and all its data
DROP TABLE audit_tmp;

CREATE VIEW open_orders AS  SELECT id,
    total
   FROM orders
  WHERE (status = 'new'::text);

ALTER TABLE orders ADD CONSTRAINT orders_customer_id_fkey FOREIGN KEY (customer_id) REFERENCES customer(id);

COMMIT;`;

const FEATURES = [
  {
    title: 'Five engines, one workflow',
    to: '/docs/engines',
    body: 'PostgreSQL, MySQL, MariaDB, Oracle and SQL Server. Extract each side once with schema_gen, diff the files with diff_gen; the database is never touched by the diff itself.',
  },
  {
    title: 'Output you can review',
    to: '/docs/reading-a-diff',
    body: 'A summary line counts statements; every drop that loses data, every column type change and every rename carries a -- sqldiffer: comment. Destructive statements stay in, flagged, so the script still converges.',
  },
  {
    title: 'Rollback included',
    to: '/docs/how-it-works#direction',
    body: '-r writes the reverse script from the same two files. On PostgreSQL both run in one transaction, so a failure part-way leaves the target untouched.',
  },
  {
    title: 'Renames, not drop + create',
    to: '/docs/reading-a-diff#renames',
    body: 'An index or constraint with the same definition and a new name is renamed in place, so large indexes are not rebuilt. Or only note it, or drop and create: --renames=apply|report|ignore.',
  },
  {
    title: 'Several schemas',
    to: '/docs/multi-schema',
    body: '--schemas=all extracts every user schema on PostgreSQL and MySQL/MariaDB. Cross-schema foreign keys and views resolve; --schema-map app=app_stg diffs schemas whose names differ.',
  },
  {
    title: 'Built for CI',
    to: '/docs/run-in-ci',
    body: '--exit-code returns 1 on drift, 0 when in sync and 2 on error. Passwords from SQLDIFFER_PASSWORD. Deterministic output, and schema files that refuse to be misread across versions.',
  },
];

// Factual, sourced statements only: what each project's own documentation says (checked November 2026).
const COMPARE = {
  tools: ['sqldiffer', 'Atlas (schema diff)', 'Liquibase (diff-changelog)', 'migra'],
  rows: [
    {
      label: 'Described by its project as',
      cells: [
        'Schema compare and diff SQL generation for two databases',
        'Manage your database schema as code',
        'Generates a changelog of deployable changesets resolving the differences between two databases',
        'Like diff but for PostgreSQL schemas; officially deprecated, final release September 2022',
      ],
    },
    {
      label: 'Databases',
      cells: [
        'PostgreSQL, MySQL, MariaDB, Oracle, SQL Server',
        'MySQL, MariaDB, PostgreSQL, SQLite, TiDB, CockroachDB, SQL Server, ClickHouse, Redshift (README list)',
        'JDBC databases; can compare databases of different types',
        'PostgreSQL',
      ],
    },
    {
      label: 'Compares',
      cells: [
        'Two schema files extracted from live databases (a missing target file = empty database)',
        'Any pair of databases, SQL or HCL files, ORM models and migration directories',
        'Two databases, or a database and a snapshot',
        'Two live databases',
      ],
    },
    {
      label: 'Output',
      cells: [
        'Plain SQL, one file or one per phase, plus a rollback script',
        'SQL, HCL, JSON and more',
        'Changelog in XML, YAML, JSON or SQL',
        'Plain SQL',
      ],
    },
    {
      label: 'Views, routines, triggers in the diff',
      cells: [
        'Included',
        'Views, functions, procedures, triggers, sequences, domains and extensions need Atlas Pro',
        'Functions, stored procedures, triggers and check constraints need Liquibase Secure',
        '—',
      ],
    },
  ],
  sources: [
    ['Atlas README', 'https://github.com/ariga/atlas'],
    ['Atlas: schema diff', 'https://atlasgo.io/declarative/diff'],
    ['Atlas: Liquibase diff alternative', 'https://atlasgo.io/guides/liquibase-diff-alternative'],
    ['Liquibase: diff-changelog', 'https://docs.liquibase.com/commands/inspection/diff-changelog.html'],
    ['Liquibase: diff', 'https://docs.liquibase.com/commands/diff.html'],
    ['migra', 'https://github.com/djrobstep/migra'],
  ],
};

function Hero() {
  const logo = {
    light: useBaseUrl('/img/sqldiffer-logo.svg'),
    dark: useBaseUrl('/img/sqldiffer-logo-dark.svg'),
  };
  return (
    <header className={styles.hero}>
      <div className="container">
        <h1 className={styles.title}>
          <ThemedImage sources={logo} alt="sqldiffer" width={390} height={96} className={styles.logo} />
        </h1>
        <p className={styles.lead}>
          Compare two database schemas and get the SQL that turns one into the other, plus the script that undoes it.
          PostgreSQL, MySQL, MariaDB, Oracle and SQL Server, from two small binaries.
        </p>
        <div className={styles.actions}>
          <Link className="button button--primary button--lg" to="/docs/getting-started">
            Get started
          </Link>
          <Link className="button button--secondary button--lg" to="/downloads">
            Download
          </Link>
        </div>
      </div>
    </header>
  );
}

function Features() {
  return (
    <section className={styles.section} aria-labelledby="features">
      <div className="container">
        <h2 id="features">What it does</h2>
        <div className={styles.grid}>
          {FEATURES.map((f) => (
            <article key={f.title} className={styles.card}>
              <h3>{f.title}</h3>
              <p>{f.body}</p>
              <Link to={f.to}>Learn more →</Link>
            </article>
          ))}
        </div>
      </div>
    </section>
  );
}

function Sample() {
  return (
    <section className={styles.section} aria-labelledby="sample">
      <div className="container">
        <h2 id="sample">What a diff looks like</h2>
        <p>
          A development database widened <code>customer.email</code>, added <code>orders.status</code>, a view and a
          foreign key, and renamed an index; production still has <code>customer.legacy_code</code> and{' '}
          <code>audit_tmp</code>. Extract both and diff:
        </p>
        <CodeBlock language="bash">{COMMANDS}</CodeBlock>
        <CodeBlock language="sql" title="release.sql">
          {DIFF}
        </CodeBlock>
        <p>
          Applied with <code>psql -v ON_ERROR_STOP=1</code>, then extracted and diffed again, the result is{' '}
          <code>-- sqldiffer: no differences</code>. <code>release_r.sql</code> takes production back.
        </p>
      </div>
    </section>
  );
}

function Verified() {
  return (
    <section className={styles.section} aria-labelledby="verified">
      <div className="container">
        <h2 id="verified">Tested by convergence, on real servers</h2>
        <p>
          Every engine runs the same test in CI: apply the diff with stop-on-error, extract again and require an empty
          diff, require identical native schema dumps of source and target, then apply the rollback and require the
          original target back. PostgreSQL 12, 16 and 17 · MySQL 8.0 and 8.4 · MariaDB 10.11 and 11.4 · Oracle 23ai
          Free · SQL Server 2022 (newest; check the latest CI run). <Link to="/docs/how-it-works#verified-by-convergence">How it works →</Link>
        </p>
      </div>
    </section>
  );
}

function Compare() {
  return (
    <section className={styles.section} aria-labelledby="compare">
      <div className="container">
        <h2 id="compare">How sqldiffer compares</h2>
        <p>
          What each tool's schema diff covers, as its own documentation describes it. "—" means the documentation does
          not describe the capability. Each tool does more than one row can say; follow the sources.
        </p>
        <div className={styles.tableWrap}>
          <table className={styles.table}>
            <thead>
              <tr>
                <th scope="col"></th>
                {COMPARE.tools.map((t) => (
                  <th key={t} scope="col">
                    {t}
                  </th>
                ))}
              </tr>
            </thead>
            <tbody>
              {COMPARE.rows.map((r) => (
                <tr key={r.label}>
                  <th scope="row">{r.label}</th>
                  {r.cells.map((c, i) => (
                    <td key={i}>{c}</td>
                  ))}
                </tr>
              ))}
            </tbody>
          </table>
        </div>
        <p className={styles.sources}>
          Sources:{' '}
          {COMPARE.sources.map(([label, href], i) => (
            <React.Fragment key={href}>
              {i > 0 && ' · '}
              <a href={href} rel="noopener noreferrer">
                {label}
              </a>
            </React.Fragment>
          ))}
        </p>
      </div>
    </section>
  );
}

export default function Home() {
  const { siteConfig } = useDocusaurusContext();
  return (
    <Layout title="Database schema compare and diff" description={siteConfig.tagline}>
      <Hero />
      <main>
        <Features />
        <Sample />
        <Verified />
        <Compare />
      </main>
    </Layout>
  );
}
