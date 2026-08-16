CREATE DATABASE sqld_mt_core;
CREATE DATABASE sqld_mt_app;
CREATE DATABASE sqld_mt_old;
CREATE TABLE sqld_mt_core.customers(id int PRIMARY KEY);
CREATE TABLE sqld_mt_app.orders(id int AUTO_INCREMENT PRIMARY KEY, customer_id int, amount decimal(10,2));
CREATE TABLE sqld_mt_old.junk(id int);
CREATE VIEW sqld_mt_old.v AS SELECT id FROM sqld_mt_core.customers;
