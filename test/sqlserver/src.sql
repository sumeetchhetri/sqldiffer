CREATE SEQUENCE s1 AS bigint START WITH 1 INCREMENT BY 5;
CREATE SEQUENCE s_new AS int START WITH 10 INCREMENT BY 2 MAXVALUE 1000 CYCLE NO CACHE;
GO
CREATE TABLE parent(id int IDENTITY(1,1) CONSTRAINT pk_parent PRIMARY KEY, name varchar(100) NOT NULL, amount decimal(12,2),
  [Order] int, status varchar(10) CONSTRAINT df_parent_status DEFAULT 'new', tags nvarchar(max), created datetime2(3));
CREATE TABLE child(id int PRIMARY KEY, parent_id int, qty int, CONSTRAINT fk_p FOREIGN KEY (parent_id) REFERENCES parent(id),
  CONSTRAINT uq_pq UNIQUE (parent_id, qty), CONSTRAINT qty_pos CHECK (qty > 0));
CREATE INDEX child_qty_idx ON child(qty) INCLUDE (parent_id);
CREATE TABLE same_but_extra(id int PRIMARY KEY, a int);
CREATE TABLE line(a int NOT NULL, b int NOT NULL, CONSTRAINT line_pk PRIMARY KEY (a, b));
CREATE TABLE line_ref(id int PRIMARY KEY, a int, b int, CONSTRAINT fk_line FOREIGN KEY (a, b) REFERENCES line(a, b) ON DELETE CASCADE);
CREATE INDEX line_ref_f ON line_ref(a DESC) WHERE a > 0;
CREATE TABLE [Odd Name]([Col]]x] int);
GO
CREATE VIEW v_parent AS SELECT id, name FROM parent;
GO
CREATE VIEW v_parent2 AS SELECT id FROM v_parent;
GO
CREATE FUNCTION add1(@i int) RETURNS int AS BEGIN RETURN @i + 1; END;
GO
CREATE PROCEDURE p1 @a int AS SELECT @a;
GO
CREATE TRIGGER parent_ai ON parent AFTER INSERT AS BEGIN SET NOCOUNT ON; END;
GO
