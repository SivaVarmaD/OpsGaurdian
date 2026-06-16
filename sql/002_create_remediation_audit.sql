CREATE TABLE IF NOT EXISTS remediation_audit (
    id BIGSERIAL PRIMARY KEY,

    incident_id VARCHAR(255),

    service_name VARCHAR(255) NOT NULL,

    action VARCHAR(255) NOT NULL,

    status VARCHAR(50) NOT NULL,

    message TEXT,

    created_at TIMESTAMP NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_remediation_audit_created_at
ON remediation_audit(created_at DESC);

CREATE INDEX IF NOT EXISTS idx_remediation_audit_service
ON remediation_audit(service_name);