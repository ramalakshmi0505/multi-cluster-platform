# Architecture

## Goal

Keep a service serving even when an entire Kubernetes cluster, or the region it
runs in, goes away. Do it without a human in the loop for the failover itself.

## Shape

Two EKS clusters, built from the same Terraform module so they are identical:

- Primary: mcp-primary in eu-central-1
- Secondary: mcp-secondary in eu-west-1

The sample service runs on both. Each cluster exposes it through an ALB. Route 53
holds a failover record: a PRIMARY record pointing at the primary ALB with a
health check on `/healthz`, and a SECONDARY record pointing at the secondary ALB.

## Request path

1. Client resolves the service hostname.
2. While the primary health check passes, Route 53 returns the primary ALB.
3. The primary ALB routes to `sample-service` in mcp-primary.

## Failure path

1. The primary service loses its ready endpoints, or the cluster or region goes
   away.
2. The Route 53 health check on `/healthz` starts failing.
3. After the failure threshold, Route 53 stops returning the primary record and
   returns the secondary.
4. Clients resolving after that point reach mcp-secondary. The response body
   names the cluster, so the failover is visible.

## Why identical clusters

The secondary is built from the same module as the primary, so it is a true
standby. If the two drifted apart, the failover would move traffic to a cluster
that behaves differently, which defeats the purpose. Terraform keeps them the
same.

## Active-passive, not active-active

This is active-passive: the secondary takes traffic only when the primary is
unhealthy. Active-active is possible with a weighted or latency record instead of
failover, and is a natural extension. Active-passive is the simpler, clearer
starting point and is enough to demonstrate the failover mechanics.
