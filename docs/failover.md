# Failover test

How to trigger a failover and measure it. Run this, then put your measured
numbers into the README Results section. Do not estimate them.

## Trigger

Make the primary service stop being ready, three ways, from least to most
disruptive:

```bash
# 1. Mark the running instances unready (uses the service's test hook)
kubectl --context primary exec deploy/sample-service -- \
  wget -qO- localhost:8080/admin/unready

# 2. Scale the primary deployment to zero
kubectl --context primary scale deploy/sample-service --replicas=0

# 3. Simulate losing the cluster: cordon and drain the nodes
```

## Observe

```bash
# Watch what the hostname resolves to
watch -n 2 "dig +short app.example.com"

# Watch which cluster answers
watch -n 2 "curl -s https://app.example.com/ | jq .cluster"
```

## Measure

- Health check interval and failure threshold: set in route53-failover
  (default 10s interval, 3 failures).
- Time to fail over: from the moment the primary goes unready to the first
  response served by the secondary. Bounded by health-check detection plus the
  record TTL (default 30s).
- Time to recover: from the primary becoming healthy again to traffic returning.

Record the real observed values. They depend on your TTL and threshold, so the
honest number is the one you measure on your setup.
