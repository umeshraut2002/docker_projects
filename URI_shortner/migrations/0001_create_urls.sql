-- PostgreSQL migration: create urls table
-- Note: gorm AutoMigrate is enabled in code for convenience,
-- but this file is provided for production workflows.

CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE IF NOT EXISTS urls (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    original_url text NOT NULL,
    short_code varchar(32) NOT NULL UNIQUE,
    click_count bigint NOT NULL DEFAULT 0,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_urls_short_code ON urls(short_code);

