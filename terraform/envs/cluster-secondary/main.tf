provider "aws" {
  region = "eu-west-1"
}

locals {
  name = "mcp-secondary"
  azs  = ["eu-west-1a", "eu-west-1b", "eu-west-1c"]
  tags = {
    platform = "multi-cluster-platform"
    role     = "secondary"
    region   = "eu-west-1"
  }
}

module "vpc" {
  source = "../../modules/vpc"
  name   = local.name
  cidr   = "10.20.0.0/16"
  azs    = local.azs
  tags   = local.tags
}

module "eks" {
  source       = "../../modules/eks-cluster"
  cluster_name = local.name
  vpc_id       = module.vpc.vpc_id
  subnet_ids   = module.vpc.private_subnets
  tags         = local.tags
}
