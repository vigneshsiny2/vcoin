locals {
  secrets_list = {
    db_password       = "/exchange/prod/db/password",
    redis_password    = "/exchange/prod/redis/password",
    jwt_private_key   = "/exchange/prod/jwt/private-key",
    aes_enc_key       = "/exchange/prod/aes/encryption-key",
    binance_api_key   = "/exchange/prod/binance/api-key",
    binance_secret    = "/exchange/prod/binance/secret-key",
    fcm_server_key    = "/exchange/prod/fcm/server-key",
  }
}

resource "aws_secretsmanager_secret" "secrets" {
  for_each = local.secrets_list
  name     = each.value
}

# The actual values should be injected outside Terraform 
# or via specific secure CI variables.

# IRSA (IAM Roles for Service Accounts) policy for EKS pods to read secrets
module "iam_assumable_role_admin" {
  source                        = "terraform-aws-modules/iam/aws//modules/iam-assumable-role-with-oidc"
  version                       = "5.30.0"
  create_role                   = true
  role_name                     = "exchange-eks-secrets-role"
  provider_url                  = replace(module.eks.cluster_oidc_issuer_url, "https://", "")
  role_policy_arns              = [aws_iam_policy.secrets_access.arn]
  oidc_fully_qualified_subjects = ["system:serviceaccount:exchange-prod:secrets-accessor"]
}

resource "aws_iam_policy" "secrets_access" {
  name        = "exchange-secrets-access"
  path        = "/"
  description = "Allows EKS pods to read secrets"

  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Effect   = "Allow"
        Action   = ["secretsmanager:GetSecretValue"]
        Resource = [for s in aws_secretsmanager_secret.secrets : s.arn]
      }
    ]
  })
}
