Prometheus Assets
-----------------
- opsguardian-rules.yaml
- servicemonitor-api.yaml
- servicemonitor-worker.yaml

Grafana Assets
--------------
- opsguardian-dashboard.json

Import dashboard JSON into Grafana.

Apply monitoring resources:

kubectl apply -f monitoring/prometheus/
