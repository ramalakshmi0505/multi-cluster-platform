variable "zone_id" { type = string }
variable "record_name" { type = string }
variable "primary_alb_dns" { type = string }
variable "secondary_alb_dns" { type = string }
variable "health_check_path" {
  type    = string
  default = "/healthz"
}
