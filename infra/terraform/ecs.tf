resource "aws_ecs_cluster" "this" {
  name = local.name

  setting {
    name  = "containerInsights"
    value = "disabled" # cost
  }
}

resource "aws_cloudwatch_log_group" "svc" {
  for_each          = local.services
  name              = "/ecs/${local.name}/${each.key}"
  retention_in_days = 7
}

locals {
  log_config = { for s in local.services : s => {
    logDriver = "awslogs"
    options = {
      awslogs-group         = aws_cloudwatch_log_group.svc[s].name
      awslogs-region        = var.region
      awslogs-stream-prefix = s
    }
  } }
}

resource "aws_ecs_task_definition" "ingestion_api" {
  family                   = "${local.name}-ingestion-api"
  requires_compatibilities = ["FARGATE"]
  network_mode             = "awsvpc"
  cpu                      = 512
  memory                   = 1024
  execution_role_arn       = aws_iam_role.execution.arn
  task_role_arn            = aws_iam_role.ingestion_api.arn

  runtime_platform {
    operating_system_family = "LINUX"
    cpu_architecture        = "X86_64"
  }

  container_definitions = jsonencode([{
    name         = "ingestion-api"
    image        = "${aws_ecr_repository.svc["ingestion-api"].repository_url}:${var.image_tag}"
    essential    = true
    portMappings = [{ containerPort = 8080, protocol = "tcp" }]
    environment = [
      { name = "SPRING_DATASOURCE_URL", value = "jdbc:postgresql://${aws_db_instance.this.endpoint}/pointflow" },
      { name = "SPRING_DATASOURCE_USERNAME", value = aws_db_instance.this.username },
      { name = "SPRING_KAFKA_BOOTSTRAP_SERVERS", value = var.kafka_bootstrap_servers },
      { name = "POINTFLOW_S3_BUCKET", value = aws_s3_bucket.raw.bucket },
      { name = "POINTFLOW_S3_REGION", value = var.region },
      # Empty endpoint/keys => real S3 + task role credentials.
      { name = "POINTFLOW_S3_ENDPOINT", value = "" },
      { name = "POINTFLOW_S3_PUBLIC_ENDPOINT", value = "" },
      { name = "POINTFLOW_S3_ACCESS_KEY", value = "" },
      { name = "POINTFLOW_S3_SECRET_KEY", value = "" },
      { name = "POINTFLOW_S3_PATH_STYLE", value = "false" },
    ]
    secrets = [
      { name = "SPRING_DATASOURCE_PASSWORD", valueFrom = "${aws_db_instance.this.master_user_secret[0].secret_arn}:password::" },
    ]
    logConfiguration = local.log_config["ingestion-api"]
  }])
}

resource "aws_ecs_task_definition" "tile_worker" {
  family                   = "${local.name}-tile-worker"
  requires_compatibilities = ["FARGATE"]
  network_mode             = "awsvpc"
  cpu                      = 512
  memory                   = 1024
  execution_role_arn       = aws_iam_role.execution.arn
  task_role_arn            = aws_iam_role.tile_worker.arn

  runtime_platform {
    operating_system_family = "LINUX"
    cpu_architecture        = "X86_64"
  }

  container_definitions = jsonencode([{
    name      = "tile-worker"
    image     = "${aws_ecr_repository.svc["tile-worker"].repository_url}:${var.image_tag}"
    essential = true
    environment = [
      { name = "KAFKA_BROKERS", value = var.kafka_bootstrap_servers },
      { name = "AWS_REGION", value = var.region },
      { name = "WORKERS", value = "2" },
    ]
    logConfiguration = local.log_config["tile-worker"]
  }])
}

resource "aws_ecs_service" "ingestion_api" {
  name            = "ingestion-api"
  cluster         = aws_ecs_cluster.this.id
  task_definition = aws_ecs_task_definition.ingestion_api.arn
  desired_count   = var.desired_count
  launch_type     = "FARGATE"

  network_configuration {
    subnets          = data.aws_subnets.default.ids
    security_groups  = [aws_security_group.services.id]
    assign_public_ip = true # no NAT gateway (cost)
  }

  deployment_circuit_breaker {
    enable   = true
    rollback = true
  }
}

resource "aws_ecs_service" "tile_worker" {
  name            = "tile-worker"
  cluster         = aws_ecs_cluster.this.id
  task_definition = aws_ecs_task_definition.tile_worker.arn
  desired_count   = var.desired_count
  launch_type     = "FARGATE"

  network_configuration {
    subnets          = data.aws_subnets.default.ids
    security_groups  = [aws_security_group.services.id]
    assign_public_ip = true
  }

  deployment_circuit_breaker {
    enable   = true
    rollback = true
  }
}
