-- multi-schema fixture: sqld_ms_<x> maps onto sqld_mt_<x> (--schema-map)
CREATE DATABASE sqld_ms_core;
CREATE DATABASE sqld_ms_app;
CREATE DATABASE sqld_ms_fresh;
CREATE TABLE sqld_ms_core.customers(id int PRIMARY KEY, name varchar(50));
CREATE VIEW sqld_ms_core.v_customers AS SELECT id, name FROM sqld_ms_core.customers;
CREATE TABLE sqld_ms_app.orders(id int AUTO_INCREMENT PRIMARY KEY, customer_id int,
  amount decimal(10,2), CONSTRAINT fk_cust FOREIGN KEY (customer_id) REFERENCES sqld_ms_core.customers(id));
-- app sorts before core but depends on it
CREATE VIEW sqld_ms_app.v_orders AS SELECT o.id, c.name FROM sqld_ms_app.orders o JOIN sqld_ms_core.v_customers c ON c.id = o.customer_id;
CREATE TABLE sqld_ms_fresh.t(id int PRIMARY KEY, order_id int, CONSTRAINT fk_ord FOREIGN KEY (order_id) REFERENCES sqld_ms_app.orders(id));
