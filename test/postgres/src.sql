CREATE SEQUENCE s1 INCREMENT BY 5;
CREATE SEQUENCE s_new INCREMENT BY 2 CACHE 10;

CREATE TABLE parent(
    id serial PRIMARY KEY,
    name varchar(100) NOT NULL,
    amount numeric(12,2),
    "Order" int,
    status text,
    tags int[]
);
CREATE TABLE child(
    id int PRIMARY KEY,
    parent_id int REFERENCES parent(id),
    qty int CONSTRAINT qty_positive CHECK (qty > 0),
    UNIQUE(parent_id, qty)
);
CREATE TABLE "MixedCase"(id int, "User" text, CONSTRAINT qty_positive CHECK (id > 0));
CREATE TABLE line(a int, b int, PRIMARY KEY (a, b));
CREATE TABLE line_ref(a int, b int, FOREIGN KEY (a, b) REFERENCES line(a, b));
CREATE INDEX child_qty_idx ON child(qty);

CREATE VIEW v_parent AS SELECT id, name FROM parent;
CREATE VIEW v_parent2 AS SELECT id FROM v_parent;
CREATE VIEW v_base AS SELECT id, name FROM parent;
CREATE VIEW v_on_base AS SELECT id FROM v_base;

CREATE FUNCTION add1(i int) RETURNS int LANGUAGE sql AS 'select i+1';
CREATE FUNCTION trg_fn() RETURNS trigger LANGUAGE plpgsql AS 'begin return new; end';
CREATE FUNCTION stmt_fn() RETURNS trigger LANGUAGE plpgsql AS 'begin return null; end';
CREATE TRIGGER parent_trg BEFORE INSERT ON parent FOR EACH ROW EXECUTE FUNCTION trg_fn();
CREATE TRIGGER parent_stmt AFTER INSERT OR UPDATE ON parent FOR EACH STATEMENT EXECUTE FUNCTION stmt_fn();
CREATE TRIGGER child_when BEFORE UPDATE ON child FOR EACH ROW WHEN (new.qty > 10) EXECUTE FUNCTION trg_fn();
CREATE TABLE same_but_extra(id int PRIMARY KEY, a int);
