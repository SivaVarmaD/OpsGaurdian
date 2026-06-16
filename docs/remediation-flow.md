# Remediation Flow

1. Alert received.
2. Incident created.
3. Event published to Redis Streams.
4. Worker consumes event.
5. Policy evaluation executed.
6. Approval requested if required.
7. Kubernetes remediation performed.
8. Notifications sent.
9. Audit logs persisted.
10. Retry or DLQ processing executed if failures occur.
