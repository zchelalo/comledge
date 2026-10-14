variable "organization" {
  description = "Owning organization used in tags."
  type        = string
  default     = "coen"
}

variable "project" {
  description = "Project name used in resource names and tags."
  type        = string
  default     = "comledge"
}

variable "environment" {
  description = "Deployment environment."
  type        = string
  default     = "production"
}

variable "cost_center" {
  description = "Cost center used in tags and cost reports."
  type        = string
  default     = "coen-comledge"
}

variable "aws_region" {
  description = "AWS region for Lightsail and S3 resources."
  type        = string
  default     = "us-east-1"
}

variable "expected_aws_account_id" {
  description = "Dedicated COEN AWS account ID. Apply fails when credentials resolve to any other account."
  type        = string

  validation {
    condition     = can(regex("^[0-9]{12}$", var.expected_aws_account_id))
    error_message = "expected_aws_account_id must be a 12-digit AWS account ID."
  }
}

variable "instance_name" {
  description = "Lightsail instance resource name."
  type        = string
  default     = "comledge-app"
}

variable "instance_bundle" {
  description = "Lightsail bundle ID. Starts at the 1 GiB micro bundle; verify current IDs with `aws lightsail get-bundles`."
  type        = string
  default     = "micro_3_0"
}

variable "key_pair_name" {
  description = "Existing Lightsail key pair used for administrative SSH. Null disables key-based SSH until one is attached."
  type        = string
  default     = null
  nullable    = true
}

variable "availability_zone" {
  description = "AZ for the instance and the data disk (region-specific, both must match)."
  type        = string
  default     = "us-east-1a"
}

variable "static_ip_name" {
  description = "Name for the Lightsail static IP."
  type        = string
  default     = "comledge-app-ip"
}

variable "app_domain" {
  description = "Canonical production hostname, without scheme. The A record is configured outside AWS."
  type        = string
  default     = "comledge.coen.mx"

  validation {
    condition     = can(regex("^[a-z0-9](?:[a-z0-9.-]{0,251}[a-z0-9])?$", var.app_domain))
    error_message = "app_domain must be a valid lowercase DNS hostname without scheme."
  }
}

variable "tls_email" {
  description = "Contact email for ACME TLS certificates. Empty omits the Caddy global email."
  type        = string
  default     = ""
}

variable "ssh_allowed_cidrs" {
  description = "CIDRs allowed to SSH. Empty disables public SSH; never use 0.0.0.0/0 in production."
  type        = list(string)
  default     = []

  validation {
    condition     = !contains(var.ssh_allowed_cidrs, "0.0.0.0/0")
    error_message = "Public SSH from 0.0.0.0/0 is not allowed."
  }
}

variable "data_disk_name" {
  description = "Lightsail block storage disk that holds PostgreSQL, keys and generated secrets."
  type        = string
  default     = "comledge-data"
}

variable "data_disk_size_gb" {
  description = "Data disk size in GB. Lightsail disks start at 8 GB."
  type        = number
  default     = 8

  validation {
    condition     = var.data_disk_size_gb >= 8
    error_message = "data_disk_size_gb must be at least 8."
  }
}

variable "data_disk_path" {
  description = "Device path where Lightsail attaches the data disk."
  type        = string
  default     = "/dev/xvdf"
}

variable "storage_bucket_name" {
  description = "Globally unique S3 bucket for article files. Null derives a stable name from the AWS account ID."
  type        = string
  default     = null
  nullable    = true
}

variable "backup_bucket_name" {
  description = "Globally unique S3 bucket for PostgreSQL backups. Null derives a stable name from the AWS account ID."
  type        = string
  default     = null
  nullable    = true
}

variable "backup_retention_days" {
  description = "Days that PostgreSQL backups are kept in S3 before expiring."
  type        = number
  default     = 14

  validation {
    condition     = var.backup_retention_days >= 7 && var.backup_retention_days <= 365
    error_message = "backup_retention_days must be between 7 and 365."
  }
}

variable "noncurrent_retention_days" {
  description = "Days that noncurrent S3 object versions are kept before expiring. Current versions never expire."
  type        = number
  default     = 90

  validation {
    condition     = var.noncurrent_retention_days >= 1 && var.noncurrent_retention_days <= 3650
    error_message = "noncurrent_retention_days must be between 1 and 3650."
  }
}

variable "budget_limit_usd" {
  description = "Monthly account budget in USD. Keep it below the MXN ceiling after exchange rate and taxes; AWS Budget only alerts."
  type        = number
  default     = 10

  validation {
    condition     = var.budget_limit_usd > 0
    error_message = "budget_limit_usd must be greater than zero."
  }
}

variable "alert_email" {
  description = "Mailbox that receives AWS Budget notifications."
  type        = string

  validation {
    condition     = can(regex("^[^@[:space:]]+@[^@[:space:]]+\\.[^@[:space:]]+$", var.alert_email))
    error_message = "alert_email must be a valid email address."
  }
}

variable "tags" {
  description = "Additional tags merged into common tags."
  type        = map(string)
  default     = {}
}
