CREATE TABLE IF NOT EXISTS runbooks (
    id BIGSERIAL PRIMARY KEY,

    incident_id VARCHAR(255) NOT NULL,

    summary TEXT NOT NULL,

    probable_causes TEXT NOT NULL,

    investigation_steps TEXT NOT NULL,

    remediation_recommendations TEXT NOT NULL,

    generated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_runbooks_incident
ON runbooks(incident_id);