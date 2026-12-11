output "raw_bucket" {
  value = aws_s3_bucket.raw.bucket
}

output "ecr_repositories" {
  value = { for k, r in aws_ecr_repository.svc : k => r.repository_url }
}

output "rds_endpoint" {
  value = aws_db_instance.this.endpoint
}

output "rds_master_secret_arn" {
  description = "Secrets Manager ARN holding the generated DB password."
  value       = aws_db_instance.this.master_user_secret[0].secret_arn
}

output "ecs_cluster" {
  value = aws_ecs_cluster.this.name
}

output "github_ci_role_arn" {
  description = "Set as the AWS_ROLE_ARN repository variable for .github/workflows/ci-cd.yml."
  value       = aws_iam_role.github_ci.arn
}
