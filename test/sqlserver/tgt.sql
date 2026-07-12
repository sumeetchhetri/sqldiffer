CREATE SEQUENCE s1 AS bigint START WITH 1 INCREMENT BY 1;
GO
CREATE TABLE parent(id int IDENTITY(1,1) CONSTRAINT pk_parent PRIMARY KEY, name varchar(50), amount decimal(10,2),
  status varchar(10), tags nvarchar(max), created datetime2(3), old_col varchar(10));
CREATE TABLE child(id int PRIMARY KEY, parent_id int, qty int, CONSTRAINT qty_chk CHECK (qty > 0), CONSTRAINT uq_old UNIQUE (parent_id, qty));
CREATE INDEX child_qty_old ON child(qty) INCLUDE (parent_id);
CREATE TABLE old_table(x int);
CREATE TABLE same_but_extra(id int PRIMARY KEY, a int, extra int);
CREATE TABLE line(a int NOT NULL, b int NOT NULL, CONSTRAINT line_pk PRIMARY KEY (a, b));
CREATE TABLE line_ref(id int PRIMARY KEY, a int, b int);
GO
CREATE VIEW v_old AS SELECT 1 AS one;
GO
