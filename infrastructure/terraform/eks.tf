module "eks" {
  source  = "terraform-aws-modules/eks/aws"
  version = "~> 19.15"

  cluster_name    = "exchange-prod"
  cluster_version = "1.29"

  vpc_id                   = module.vpc.vpc_id
  subnet_ids               = module.vpc.private_subnets
  control_plane_subnet_ids = module.vpc.public_subnets

  eks_managed_node_groups = {
    general = {
      min_size     = 2
      max_size     = 10
      desired_size = 3
      instance_types = ["t3.medium"]
      labels = {
        role = "general"
      }
    }
    websocket = {
      min_size     = 2
      max_size     = 10
      desired_size = 3
      instance_types = ["t3.large"]
      labels = {
        role = "websocket"
      }
      taints = [
        {
          key    = "dedicated"
          value  = "websocket"
          effect = "NO_SCHEDULE"
        }
      ]
    }
    risk = {
      min_size     = 1
      max_size     = 5
      desired_size = 2
      instance_types = ["t3.medium"]
      labels = {
        role = "risk"
      }
    }
  }

  manage_aws_auth_configmap = true
}
