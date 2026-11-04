variable "github_deploy_enabled" {
  description = "Create the GitHub Actions OIDC deployment role."
  type        = bool
  default     = false
}

variable "github_repository" {
  description = "GitHub repository allowed to assume the deployment role, as owner/name."
  type        = string
  default     = "zchelalo/comledge"
}

variable "github_oidc_subject" {
  description = "Exact immutable GitHub OIDC subject allowed to assume the deployment role."
  type        = string
  default     = "repo:zchelalo@65685698/comledge@1360614089:environment:production"
}

variable "github_oidc_provider_arn" {
  description = "Existing GitHub OIDC provider ARN. Empty discovers the standard provider."
  type        = string
  default     = ""
}

variable "github_create_oidc_provider" {
  description = "Create the GitHub OIDC provider when it does not already exist."
  type        = bool
  default     = false
}

resource "aws_iam_openid_connect_provider" "github" {
  count = var.github_deploy_enabled && var.github_create_oidc_provider ? 1 : 0
  url   = "https://token.actions.githubusercontent.com"

  client_id_list = ["sts.amazonaws.com"]
  thumbprint_list = [
    "06d927fecd0a84aeba28aad1d808139470fe95c3",
    "2d74d6dfd96eea55ad7baafa0d3c6552b2dadc37",
    "ab9d0263244dd0326eb67015705a667e79cfe998",
    "6938fd4d98bab03faadb97b34396831e3780aea1",
    "1c58a3a8518e8759bf075b76b750d4f2df264fdd",
  ]
}

data "aws_iam_openid_connect_provider" "github" {
  count = var.github_deploy_enabled && !var.github_create_oidc_provider && var.github_oidc_provider_arn == "" ? 1 : 0
  url   = "https://token.actions.githubusercontent.com"
}

locals {
  github_oidc_provider_arn = var.github_oidc_provider_arn != "" ? var.github_oidc_provider_arn : try(
    aws_iam_openid_connect_provider.github[0].arn,
    data.aws_iam_openid_connect_provider.github[0].arn,
    "",
  )
}

resource "terraform_data" "github_oidc_guard" {
  count = var.github_deploy_enabled ? 1 : 0
  input = local.github_oidc_provider_arn

  lifecycle {
    precondition {
      condition     = local.github_oidc_provider_arn != ""
      error_message = "Set github_oidc_provider_arn to an existing GitHub OIDC provider or create the standard provider before enabling GitHub deploy."
    }
  }
}

data "aws_iam_policy_document" "github_deploy_assume_role" {
  count = var.github_deploy_enabled ? 1 : 0

  statement {
    actions = ["sts:AssumeRoleWithWebIdentity"]

    principals {
      type        = "Federated"
      identifiers = [local.github_oidc_provider_arn]
    }

    condition {
      test     = "StringEquals"
      variable = "token.actions.githubusercontent.com:aud"
      values   = ["sts.amazonaws.com"]
    }

    condition {
      test     = "StringEquals"
      variable = "token.actions.githubusercontent.com:sub"
      values   = [var.github_oidc_subject]
    }
  }
}

data "aws_iam_policy_document" "github_deploy" {
  count = var.github_deploy_enabled ? 1 : 0

  statement {
    sid = "ManageTemporaryDeploySsh"
    actions = [
      "lightsail:CloseInstancePublicPorts",
      "lightsail:GetInstance",
      "lightsail:GetStaticIp",
      "lightsail:OpenInstancePublicPorts",
    ]
    resources = ["*"]
  }
}

resource "aws_iam_role" "github_deploy" {
  count              = var.github_deploy_enabled ? 1 : 0
  name               = "${var.project}-github-deploy"
  assume_role_policy = data.aws_iam_policy_document.github_deploy_assume_role[0].json
  tags               = local.common_tags
}

resource "aws_iam_role_policy" "github_deploy" {
  count  = var.github_deploy_enabled ? 1 : 0
  name   = "lightsail-deploy"
  role   = aws_iam_role.github_deploy[0].id
  policy = data.aws_iam_policy_document.github_deploy[0].json
}
