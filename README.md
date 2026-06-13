# Multi-Cluster Platform

**A highly available microservices platform across two Kubernetes clusters, with health-checked failover.**

A reference platform that runs a microservice on two Amazon EKS clusters in
different AWS regions, routes traffic with health-checked DNS failover, and gives
teams a paved CI/CD path to ship to both clusters at once. It also ships a small
Go tool that reports which teams have adopted the golden path.

The focus is the thing most platform portfolios skip: what actually happens when
a whole cluster goes away, and how the platform keeps serving without a human in
the loop.

> Status: reference implementation and portfolio project. It is built to run on
> real EKS clusters and to be read by engineers. It does not represent any
> employer's production system.

---

## The idea in one diagram

```mermaid
flowchart TD
    User["User traffic"]
    DNS["Route 53<br/>health-checked failover record"]

    subgraph P["Primary cluster — eu-central-1"]
        IngP["Ingress"] --> SvcP["sample-service (Go)"]
    end
    subgraph S["Secondary cluster — eu-west-1"]
        IngS["Ingress"] --> SvcS["sample-service (Go)"]
    end

    User --> DNS
    DNS -->|healthy| IngP
    DNS -->|primary unhealthy| IngS

    HC["Route 53 health checks<br/>hit /healthz on each cluster"]
    HC -.watches.-> IngP
    HC -.watches.-> IngS
```

Traffic goes to the primary cluster while it is healthy. Route 53 health checks
hit the service's `/healthz` on each cluster. If the primary stops answering, DNS
fails over to the secondary automatically. When the primary recovers, traffic
returns to it.

---

## How this maps to a senior platform engineering role

This project was built against a real Senior Platform Engineer job description.
Each requirement maps to something concrete here.

| What the role asks for | Where it is in this repo |
|---|---|
| Highly available platform across multiple Kubernetes clusters | Two EKS clusters in two regions, `terraform/envs/` |
| Build and operate a microservices platform on Kubernetes | `sample-service/`, `terraform/modules/eks-cluster/` |
| Tools to drive CI/CD and platform-component adoption | `golden-path/` reusable pipeline, `adoption-cli/` Go tool |
| Automate operational tasks and infrastructure as code | All of `terraform/` |
| Integrate telemetry and observability, with notification and response | `observability/`, alert rules and routing |
| CI/CD pipelines across multiple environments | `golden-path/` promotes staging then production |
| Proficiency in Go | `sample-service/` and `adoption-cli/` are Go |
| Highly available, scalable, distributed systems | The whole failover design, `docs/failover.md` |

---

## Failover behaviour

The point of the project is what happens during a failure, so that is measured,
not asserted.

- Detection: Route 53 health checks poll `/healthz` on each cluster.
- Failover: when the primary fails its health check, DNS resolves to the
  secondary on the next lookup, bounded by the record TTL.
- Recovery: when the primary passes again, traffic returns to it.

Record your measured numbers here after a real failover test. Use measured
values only.

- Health check interval and failure threshold: `<fill>`
- Observed time to fail over (detection plus TTL): `<measure>`
- Time to recover to primary: `<measure>`

There are no failover numbers in this README that have not been measured. Replace
the placeholders above with your own results from `docs/failover.md`.

---

## Repository layout

```
multi-cluster-platform/
  terraform/
    modules/eks-cluster/      Reusable EKS cluster
    modules/vpc/              Per-region VPC
    modules/route53-failover/ Health-checked DNS failover record
    envs/cluster-primary/     eu-central-1
    envs/cluster-secondary/   eu-west-1
  sample-service/             Go microservice with health and readiness probes
  golden-path/                Reusable CI/CD that ships to both clusters
  adoption-cli/               Go tool reporting golden-path adoption per team
  observability/              Prometheus, Grafana, alert rules and routing
  docs/                       Architecture, failover, golden path, observability
```

---

## Quick start

Assumes an AWS account, `kubectl`, `terraform`, `helm`, and a Go toolchain.

```bash
# 1. Stand up the primary cluster (eu-central-1)
cd terraform/envs/cluster-primary
terraform init && terraform apply

# 2. Stand up the secondary cluster (eu-west-1)
cd ../cluster-secondary
terraform init && terraform apply

# 3. Deploy the sample service to both clusters
kubectl --context primary   apply -f sample-service/k8s/
kubectl --context secondary apply -f sample-service/k8s/

# 4. Create the health-checked failover DNS record
#    (handled by terraform/modules/route53-failover, wired in the env configs)

# 5. Test failover: scale the primary service to zero and watch DNS move
kubectl --context primary scale deploy/sample-service --replicas=0
#    then resolve the service hostname and confirm it points to the secondary
```

See [`docs/architecture.md`](docs/architecture.md) for the full design and
[`docs/failover.md`](docs/failover.md) for the failover test procedure.

---

## License

Apache-2.0. See [LICENSE](LICENSE).
