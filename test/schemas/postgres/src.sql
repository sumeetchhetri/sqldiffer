-- multi-schema fixture; the target has app as app_stg (--schema-map app=app_stg)
CREATE SCHEMA core;
CREATE SCHEMA app;
CREATE SCHEMA fresh;
CREATE TABLE public.p(id int PRIMARY KEY);
CREATE TABLE core.customers(id int PRIMARY KEY, name text);
CREATE SEQUENCE core.s1 INCREMENT BY 3;
CREATE VIEW core.v_customers AS SELECT id, name FROM core.customers;
CREATE TABLE app.orders(id serial PRIMARY KEY, customer_id int REFERENCES core.customers(id), amount numeric(10,2));
CREATE INDEX orders_cust_idx ON app.orders(customer_id);
-- app sorts before core but depends on it
CREATE VIEW app.v_orders AS SELECT o.id, c.name FROM app.orders o JOIN core.v_customers c ON c.id = o.customer_id;
CREATE FUNCTION app.total(i int) RETURNS int LANGUAGE sql AS 'select i';
-- schema missing from the target, with an FK into a mapped schema
CREATE TABLE fresh.t(id int PRIMARY KEY, order_id int REFERENCES app.orders(id));
