provider "aws" {
  region = "eu-central-1"
}

locals {
  name = "mcp-primary"
  azs  = ["eu-central-1a", "eu-central-1b", "eu-central-1c"]
  tags = {
    platform = "multi-cluster-platform"
    role     = "primary"
    region   = "eu-central-1"
  }
}

module "vpc" {
  source = "../../modules/vpc"
  name   = local.name
  cidr   = "10.10.0.0/16"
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
