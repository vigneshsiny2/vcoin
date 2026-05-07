module "db" {
  source  = "terraform-aws-modules/rds/aws"
  version = "~> 6.1"

  identifier = "exchange-prod-db"
  engine     = "postgres"
  engine_version = "15.3"
  instance_class = "db.r6g.large"

  allocated_storage     = 100
  storage_type          = "gp3"
  storage_encrypted     = true

  db_name  = "exchange"
  username = "exchange_admin"
  password = jsondecode(data.aws_secretsmanager_secret_version.db_password.secret_string)["password"]
  port     = 5432

  multi_az = true
  subnet_ids             = module.vpc.private_subnets
  vpc_security_group_ids = [aws_security_group.db.id]

  maintenance_window      = "Sun:00:00-Sun:03:00"
  backup_window           = "03:00-06:00"
  backup_retention_period = 7
  deletion_protection     = true

  parameters = [
    { name = "max_connections", value = "500", apply_method = "pending-reboot" },
    { name = "shared_buffers", value = "262144", apply_method = "pending-reboot" },
    { name = "log_min_duration_statement", value = "1000", apply_method = "immediate" }
  ]
}

module "db_replica" {
  source  = "terraform-aws-modules/rds/aws"
  version = "~> 6.1"
  
  identifier = "exchange-prod-db-replica"
  replicate_source_db = module.db.db_instance_id
  instance_class      = "db.r6g.medium"
  storage_type        = "gp3"

  vpc_security_group_ids = [aws_security_group.db.id]
  multi_az               = false
}
