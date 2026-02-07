CREATE TABLE parent(id int AUTO_INCREMENT PRIMARY KEY, name varchar(100) NOT NULL, amount decimal(12,2), `Order` int, flag tinyint unsigned DEFAULT 1, status varchar(10) DEFAULT 'new');
CREATE TABLE child(id int PRIMARY KEY, parent_id int, qty int, CONSTRAINT fk_p FOREIGN KEY (parent_id) REFERENCES parent(id), CONSTRAINT uq_pq UNIQUE(parent_id, qty), CONSTRAINT qty_pos CHECK (qty > 0));
CREATE INDEX child_qty_idx ON child(qty);
CREATE VIEW v_parent AS SELECT id, name FROM parent;
CREATE TRIGGER parent_bi BEFORE INSERT ON parent FOR EACH ROW SET NEW.name = UPPER(NEW.name);
CREATE FUNCTION add1(i int) RETURNS int DETERMINISTIC RETURN i + 1;
CREATE PROCEDURE p1(IN a int) SELECT a;
