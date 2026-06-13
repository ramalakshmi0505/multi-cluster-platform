# Observability and response

Dashboards are not enough. The platform needs to turn a problem into a
notification and a response.

## Signals

- Ready endpoints per cluster, so you can see a cluster losing capacity.
- Request rate per cluster, so a failover is visible as traffic shifting.
- Primary health-check status, so you know when failover is active.

## Alerts

`alerts.yaml` fires on:

- ServiceNoReadyEndpoints: a cluster's service has no ready endpoints, which
  means it will fail its health check and shed traffic to the standby.
- HighErrorRate: 5xx rate above 5% in a cluster.
- FailoverActive: the primary health check is failing and traffic is moving.

## Response path

`alertmanager-routing.yaml` sends critical alerts to an on-call receiver and
warnings to a channel. That is the difference between a dashboard nobody is
watching and a platform that tells you when something is wrong.
