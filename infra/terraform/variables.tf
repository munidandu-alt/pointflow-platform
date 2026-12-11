variable "project" {
  type    = string
  default = "pointflow"
}

variable "environment" {
  type    = string
  default = "dev"
}

variable "region" {
  type    = string
  default = "ap-southeast-2"
}

variable "budget_limit_usd" {
  description = "Monthly AWS cost budget in USD."
  type        = number
  default     = 20
}

variable "budget_alert_email" {
  description = "Email that receives AWS Budget alerts (set in terraform.tfvars, never commit it with secrets)."
  type        = string
}

variable "db_instance_class" {
  type    = string
  default = "db.t4g.micro"
}

variable "image_tag" {
  description = "Container image tag deployed to ECS (CI sets this to the git SHA)."
  type        = string
  default     = "latest"
}

variable "desired_count" {
  description = "Tasks per ECS service. 0 keeps the services defined but stopped to protect the $20 budget."
  type        = number
  default     = 0
}

variable "kafka_bootstrap_servers" {
  description = "Kafka bootstrap servers reachable from ECS. MSK is intentionally not provisioned (cost); point this at an external/serverless Kafka."
  type        = string
  default     = "kafka.invalid:9092"
}

variable "github_repository" {
  description = "owner/repo allowed to assume the CI deploy role via GitHub OIDC."
  type        = string
  default     = "munidandu-alt/pointflow-platform"
}

variable "create_github_oidc_provider" {
  description = "Set false if the account already has the token.actions.githubusercontent.com OIDC provider."
  type        = bool
  default     = true
}
