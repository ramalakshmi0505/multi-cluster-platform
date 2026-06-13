# Health-checked DNS failover. Route 53 polls /healthz on the primary ALB. While
# it is healthy, the record resolves to the primary. When it fails, Route 53
# serves the secondary record instead. This is the core of the failover story.

resource "aws_route53_health_check" "primary" {
  fqdn              = var.primary_alb_dns
  port              = 443
  type              = "HTTPS"
  resource_path     = var.health_check_path
  failure_threshold = 3
  request_interval  = 10
}

resource "aws_route53_record" "primary" {
  zone_id        = var.zone_id
  name           = var.record_name
  type           = "CNAME"
  ttl            = 30
  set_identifier = "primary"
  records        = [var.primary_alb_dns]

  failover_routing_policy { type = "PRIMARY" }
  health_check_id = aws_route53_health_check.primary.id
}

resource "aws_route53_record" "secondary" {
  zone_id        = var.zone_id
  name           = var.record_name
  type           = "CNAME"
  ttl            = 30
  set_identifier = "secondary"
  records        = [var.secondary_alb_dns]

  failover_routing_policy { type = "SECONDARY" }
}
