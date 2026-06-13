# Environments

Two identical clusters, built from the same modules.

| Env | Cluster | Region | CIDR |
|---|---|---|---|
| cluster-primary | mcp-primary | eu-central-1 | 10.10.0.0/16 |
| cluster-secondary | mcp-secondary | eu-west-1 | 10.20.0.0/16 |

Apply the primary first, then the secondary. Each produces an ALB hostname once
the sample service ingress is created. Feed those two hostnames into the
`route53-failover` module to create the health-checked failover record:

```hcl
module "failover" {
  source            = "../../modules/route53-failover"
  zone_id           = "ZXXXXXXXXXXXXX"
  record_name       = "app.example.com"
  primary_alb_dns   = "<primary ALB hostname>"
  secondary_alb_dns = "<secondary ALB hostname>"
}
```
