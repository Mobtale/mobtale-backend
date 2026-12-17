-- Runs once when the local Postgres volume is first created.
-- A separate database for tests, so `make test` never touches dev data.
CREATE DATABASE mobtale_test OWNER mobtale;
