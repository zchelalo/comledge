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

variable "github_oidc_provider_arn" {
  description = "Existing GitHub OIDC provider ARN. Empty discovers the standard provider."
  type        = string
  default     = ""
}

data "aws_iam_openid_connect_provider" "github" {
  count = var.github_deploy_enabled && var.github_oidc_provider_arn == "" ? 1 : 0
  url   = "https://token.actions.githubusercontent.com"
}

locals {
  github_oidc_provider_arn = var.github_oidc_provider_arn != "" ? var.github_oidc_provider_arn : try(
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
      values   = ["repo:${var.github_repository}:environment:production"]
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
