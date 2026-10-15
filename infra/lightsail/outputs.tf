output "instance_name" {
  description = "Lightsail instance name (for CLI and recovery scripts)."
  value       = aws_lightsail_instance.app.name
}

output "instance_public_ip" {
  description = "Current instance public IP. May differ from the static IP until the attachment settles."
  value       = aws_lightsail_instance.app.public_ip_address
}

output "static_ip" {
  description = "Attached static IP. Point the external A record for app_domain here."
  value       = aws_lightsail_static_ip.app.ip_address
}

output "app_domain" {
  description = "Production hostname served by Caddy once DNS propagates."
  value       = var.app_domain
}

output "app_url" {
  description = "Canonical production URL."
  value       = "https://${var.app_domain}"
}

output "ssh_command_hint" {
  description = "Example SSH command using the administrative key. Prefer a sourced IP or the Lightsail browser SSH."
  value       = "ssh -i <secure-path>/<key>.pem ubuntu@${aws_lightsail_static_ip.app.ip_address}"
}

output "data_disk_name" {
  description = "Lightsail disk that holds PostgreSQL, JWT keys and generated database passwords."
  value       = aws_lightsail_disk.data.name
}

output "data_disk_device_path" {
  description = "Device path where the data disk is attached."
  value       = var.data_disk_path
}

output "files_bucket" {
  description = "Private S3 bucket for article files. Set STORAGE_BUCKET to this value."
  value       = aws_s3_bucket.files.id
}

output "backups_bucket" {
  description = "Private S3 bucket for PostgreSQL backups."
  value       = aws_s3_bucket.backups.id
}

output "runtime_iam_user" {
  description = "IAM user allowed to manage both buckets. Create its access key once after apply and store it on the VM."
  value       = aws_iam_user.runtime.name
}

output "budget_name" {
  description = "AWS Budget that alerts on the monthly account cost."
  value       = aws_budgets_budget.monthly.name
}

output "bootstrap_command" {
  description = "Run once on the instance to install PostgreSQL on the data disk, Caddy and the API service."
  value = trimspace(join(" ", [
    "COMLEGDE_APP_DOMAIN='${var.app_domain}'",
    "COMLEGDE_ENVIRONMENT='${var.environment}'",
    "COMLEGDE_AWS_REGION='${var.aws_region}'",
    "COMLEGDE_STORAGE_BUCKET='${aws_s3_bucket.files.id}'",
    "COMLEGDE_BACKUP_BUCKET='${aws_s3_bucket.backups.id}'",
    "COMLEGDE_TLS_EMAIL='${var.tls_email}'",
    "COMLEGDE_DATA_DISK_DEVICE='${var.data_disk_path}'",
    "COMLEGDE_BACKUP_SCRIPT='infra/lightsail/runtime/scripts/backup-postgres.sh'",
    "sudo -E bash infra/lightsail/scripts/bootstrap-instance.sh",
  ]))
}

output "api_health_url" {
  description = "Local health check used by the deployment script."
  value       = "http://127.0.0.1:8000/api/health"
}
