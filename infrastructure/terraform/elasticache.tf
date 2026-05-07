resource "aws_elasticache_replication_group" "redis" {
  replication_group_id          = "exchange-redis-cluster"
  description                   = "Redis cluster for Exchange platform"
  node_type                     = "cache.r6g.large"
  port                          = 6379
  parameter_group_name          = "default.redis7.cluster.on"
  engine_version                = "7.0"
  
  automatic_failover_enabled    = true
  multi_az_enabled              = true
  num_cache_clusters            = 3 # 1 primary + 2 replicas
  
  subnet_group_name             = aws_elasticache_subnet_group.redis.name
  security_group_ids            = [aws_security_group.redis.id]
  
  at_rest_encryption_enabled    = true
  transit_encryption_enabled    = true
  auth_token                    = jsondecode(data.aws_secretsmanager_secret_version.redis_password.secret_string)["password"]

  maintenance_window = "sun:05:00-sun:09:00"
}

resource "aws_elasticache_subnet_group" "redis" {
  name       = "exchange-redis-subnet"
  subnet_ids = module.vpc.private_subnets
}
