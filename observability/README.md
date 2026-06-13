# Observability

Prometheus and Grafana per cluster, plus alert rules that fire on the conditions
that matter for a multi-cluster platform: a cluster's service going unhealthy, a
failover happening, and error-rate spikes. Alerts route to a defined receiver so
there is a notification and response path, not just a dashboard.

- `prometheus-values.yaml` installs the kube-prometheus-stack.
- `alerts.yaml` holds the multi-cluster alert rules.
- `alertmanager-routing.yaml` shows how alerts reach a receiver (the "notification
  and response" part of the platform).
- `grafana-dashboards/multi-cluster-health.json` shows both clusters side by side.
