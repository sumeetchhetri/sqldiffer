CREATE TABLE parent(id int AUTO_INCREMENT PRIMARY KEY, name varchar(50), amount decimal(10,2), flag tinyint unsigned DEFAULT 1, status varchar(10), old_col text);
CREATE TABLE child(id int PRIMARY KEY, parent_id int, qty int, CONSTRAINT qty_chk CHECK (qty > 0), CONSTRAINT uq_old UNIQUE (parent_id, qty));
CREATE INDEX child_qty_old ON child(qty);
CREATE TABLE old_table(x int);
CREATE TABLE same_but_extra(id int PRIMARY KEY, a int, extra int);
CREATE TABLE line(a int, b int, PRIMARY KEY (a, b));
CREATE TABLE line_ref(id int PRIMARY KEY, a int, b int);
CREATE TABLE fk_auto(id int PRIMARY KEY, pid int);
CREATE INDEX only_in_tgt ON fk_auto(pid);
