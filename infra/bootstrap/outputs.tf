output "state_bucket_name" {
  description = "S3 bucket to use in backend configuration."
  value       = aws_s3_bucket.terraform_state.id
}

output "github_deploy_role_arn" {
  description = "Role ARN to store as the AWS_DEPLOY_ROLE_ARN GitHub environment secret."
  value       = try(aws_iam_role.github_deploy[0].arn, null)
}

output "backend_config_example" {
  description = "Backend configuration values for infra/lightsail."
  value = {
    bucket       = aws_s3_bucket.terraform_state.id
    key          = "production/lightsail/terraform.tfstate"
    region       = var.aws_region
    encrypt      = true
    use_lockfile = true
  }
}
