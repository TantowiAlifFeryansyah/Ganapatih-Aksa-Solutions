-- Enable uuid generation via pgcrypto
CREATE EXTENSION IF NOT EXISTS pgcrypto;


-- Main URL mapping table
CREATE TABLE IF NOT EXISTS url_mappings (
id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
token VARCHAR(16) NOT NULL UNIQUE,
long_url TEXT NOT NULL,
url_hash CHAR(64) NOT NULL UNIQUE,
created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);


-- Basic click analytics table
CREATE TABLE IF NOT EXISTS url_clicks (
id BIGSERIAL PRIMARY KEY,
mapping_id UUID NOT NULL REFERENCES url_mappings(id) ON DELETE CASCADE,
user_agent TEXT,
referrer TEXT,
ip_hash CHAR(64),
clicked_at TIMESTAMPTZ NOT NULL DEFAULT now()
);


-- Helpful index for analytics reads
CREATE INDEX IF NOT EXISTS ix_clicks_mapping_id ON url_clicks(mapping_id);