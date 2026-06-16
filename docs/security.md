# Security Considerations

- Kubernetes RBAC limits remediation permissions to the verbs and resources the
  worker actually needs (get/update/patch on deployments).
- Secrets are managed through Kubernetes Secrets.
- Approval workflows gate high-risk actions.
- NetworkPolicies restrict pod communication.
- Slack and AI credentials are externalized via configuration and never committed.
