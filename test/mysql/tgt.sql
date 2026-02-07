CREATE TABLE parent(id int AUTO_INCREMENT PRIMARY KEY, name varchar(50), amount decimal(10,2), flag tinyint unsigned DEFAULT 1, status varchar(10), old_col text);
CREATE TABLE child(id int PRIMARY KEY, parent_id int, qty int);
CREATE INDEX child_qty_old ON child(qty);
CREATE TABLE old_table(x int);
