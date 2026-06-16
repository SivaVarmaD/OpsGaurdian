CREATE TABLE IF NOT EXISTS remediation_approvals (
    id BIGSERIAL PRIMARY KEY,

    incident_id VARCHAR(255),

    service_name VARCHAR(255) NOT NULL,

    action VARCHAR(255) NOT NULL,

    status VARCHAR(50) NOT NULL DEFAULT 'pending',

    requested_at TIMESTAMP NOT NULL DEFAULT NOW(),

    reviewed_at TIMESTAMP,

    reviewer VARCHAR(255),

    comments TEXT
);

CREATE INDEX IF NOT EXISTS idx_approvals_status
ON remediation_approvals(status);