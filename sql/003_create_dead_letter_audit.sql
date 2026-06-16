-- File: sql/003_create_dead_letter_audit.sql

CREATE TABLE IF NOT EXISTS remediation_dead_letters (
    id BIGSERIAL PRIMARY KEY,

    incident_id VARCHAR(255),

    service_name VARCHAR(255),

    action VARCHAR(255),

    error_message TEXT,

    attempts INTEGER,

    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_dead_letters_created_at
ON remediation_dead_letters(created_at DESC);