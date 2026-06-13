# sample-service

A small Go HTTP service used to make multi-cluster failover observable.

| Endpoint | Purpose |
|---|---|
| `/` | Returns the cluster and region that served the request, as JSON |
| `/healthz` | Liveness. Route 53 health checks and the kubelet hit this |
| `/readyz` | Readiness. Returns 503 when the instance is marked unready |
| `/admin/unready` | Test hook to simulate a failure and drive failover |

Build and run locally:

```bash
go build -o sample-service .
CLUSTER_NAME=primary AWS_REGION=eu-central-1 ./sample-service
curl localhost:8080/
```

The response names the cluster, so when DNS fails over to the secondary the
change is visible in the body.
