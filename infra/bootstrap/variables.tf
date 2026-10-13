variable "organization" {
  description = "Owning organization used in tags."
  type        = string
  default     = "coen"
}

variable "project" {
  description = "Project name used in tags."
  type        = string
  default     = "comledge"
}

variable "cost_center" {
  description = "Cost center used in tags and cost reports."
  type        = string
  default     = "coen-comledge"
}

variable "aws_region" {
  description = "AWS region for the Terraform state backend."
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

variable "state_bucket_name" {
  description = "Globally unique S3 bucket name for Terraform state."
  type        = string

  validation {
    condition     = length(var.state_bucket_name) >= 3 && length(var.state_bucket_name) <= 63
    error_message = "state_bucket_name must be a valid globally unique S3 bucket name."
  }
}

variable "tags" {
  description = "Additional tags merged into common tags."
  type        = map(string)
  default     = {}
}
