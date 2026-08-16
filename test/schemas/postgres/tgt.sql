CREATE SCHEMA core;
CREATE SCHEMA app_stg;
CREATE SCHEMA old;
CREATE TABLE public.p(id int PRIMARY KEY);
CREATE TABLE core.customers(id int PRIMARY KEY);
CREATE TABLE app_stg.orders(id serial PRIMARY KEY, customer_id int, amount numeric(10,2));
CREATE FUNCTION app_stg.total(i int) RETURNS int LANGUAGE sql AS 'select i + 0';
-- schema missing from the source; its view depends on another schema
CREATE TABLE old.junk(id int);
CREATE VIEW old.v AS SELECT id FROM core.customers;
