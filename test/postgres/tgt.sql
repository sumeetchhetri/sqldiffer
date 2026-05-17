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
