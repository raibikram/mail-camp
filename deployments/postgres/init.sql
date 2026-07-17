-- Create contacts table
CREATE TABLE IF NOT EXISTS contacts (
    id         BIGSERIAL PRIMARY KEY,
    name       TEXT        NOT NULL,
    email      TEXT        NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Create failed_deliveries (dead-letter queue) table
CREATE TABLE IF NOT EXISTS failed_deliveries (
    id         BIGSERIAL PRIMARY KEY,
    contact_id BIGINT      NOT NULL REFERENCES contacts(id) ON DELETE CASCADE,
    error_msg  TEXT        NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Index for fast lookups by email
CREATE UNIQUE INDEX IF NOT EXISTS idx_contacts_email ON contacts(email);

-- Index for DLQ queries by contact
CREATE INDEX IF NOT EXISTS idx_failed_deliveries_contact_id ON failed_deliveries(contact_id);
