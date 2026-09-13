CREATE SEQUENCE s1 INCREMENT BY 1;

CREATE TABLE parent(
    id serial PRIMARY KEY,
    name varchar(50),
    amount numeric(10,2),
    status text DEFAULT 'new',
    tags int[],
    old_col text
);
CREATE TABLE child(id int PRIMARY KEY, parent_id int, qty int, CONSTRAINT qty_chk CHECK (qty > 0), CONSTRAINT uq_old UNIQUE (parent_id, qty));
CREATE INDEX child_qty_old ON child(qty);
CREATE TABLE old_table(x int);
CREATE TABLE line(a int, b int, PRIMARY KEY (a, b));
CREATE TABLE line_ref(a int, b int);

CREATE VIEW v_old AS SELECT 1 AS one;
CREATE VIEW v_base AS SELECT id FROM parent;
CREATE VIEW v_on_base AS SELECT id FROM v_base;
CREATE TABLE same_but_extra(id int PRIMARY KEY, a int, extra int);

-- P9: PostgreSQL coverage
CREATE TYPE color AS ENUM ('red', 'green', 'blue');
CREATE TYPE size AS ENUM ('s', 'l');
CREATE TYPE oldtype AS ENUM ('x');
CREATE DOMAIN posint AS int CHECK (VALUE >= 0);
CREATE TABLE paint(id int, c color DEFAULT 'red', sz size, n posint);
CREATE TABLE ident_change(id int GENERATED ALWAYS AS IDENTITY, v int);
CREATE TABLE ident_drop(id int GENERATED ALWAYS AS IDENTITY, v int);
CREATE TABLE meas(id int, logdate date NOT NULL, v int) PARTITION BY RANGE (logdate);
CREATE TABLE meas_2025 PARTITION OF meas FOR VALUES FROM ('2025-01-01') TO ('2025-07-01');
CREATE TABLE meas_old PARTITION OF meas FOR VALUES FROM ('2020-01-01') TO ('2021-01-01');
CREATE SEQUENCE owned_seq;
CREATE FUNCTION repl_fn(i int) RETURNS int LANGUAGE sql AS 'select i';
CREATE VIEW v_repl AS SELECT repl_fn(1) AS r;
COMMENT ON TABLE parent IS 'old comment';
COMMENT ON TABLE old_table IS 'gone';
CREATE VIEW v_amount AS SELECT id, amount FROM parent;
