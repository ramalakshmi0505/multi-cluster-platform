# Terraform

Stands up two EKS clusters in two AWS regions and the health-checked Route 53
record that fails traffic over between them.

```
terraform/
  modules/
    vpc/                Per-region VPC
    eks-cluster/        Reusable EKS cluster
    route53-failover/   Primary and secondary DNS records with health checks
  envs/
    cluster-primary/    eu-central-1
    cluster-secondary/  eu-west-1
```

The two clusters are identical by design, built from the same module, so the
secondary is a true standby rather than a different setup. Apply the primary
first, then the secondary, then wire the failover record.
