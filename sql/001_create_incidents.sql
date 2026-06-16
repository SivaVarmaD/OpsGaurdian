CREATE TABLE IF NOT EXISTS incidents (
    id UUID PRIMARY KEY,

    title TEXT NOT NULL,

    severity VARCHAR(20) NOT NULL,

    status VARCHAR(20) NOT NULL,

    service_name VARCHAR(255) NOT NULL,

    description TEXT,

    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_incidents_created_at
ON incidents(created_at);

CREATE INDEX IF NOT EXISTS idx_incidents_status
ON incidents(status);