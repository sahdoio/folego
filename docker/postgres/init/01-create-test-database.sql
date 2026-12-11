-- Runs once, when the postgres volume is created. Tests use their own database and
-- isolate themselves further in a throw-away schema per test (internal/database/databasetest).
CREATE DATABASE folego_test;
