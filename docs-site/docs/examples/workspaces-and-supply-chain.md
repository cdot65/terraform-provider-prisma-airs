# Parent workspaces, IAM policies, and Supply Chain Security

Create a parent Prisma AIRS workspace with a dedicated SCM IAM scope and access policy, scope Runtime Security, Red Teaming, and Gateway resources to that workspace, configure a Gateway egress allowlist and tagged integration with a custom slug, and provision a unified Supply Chain Security Group with a trusted skill artifact override.

## Before you start

Load [shared OAuth environment variables](../getting-started/authentication.md) and install provider `~> 0.14.1`. Ensure your service account has Platform/Workspace, SCM IAM, Runtime Security, Red Teaming, Gateway, and Supply Chain Security permissions.

## Configure and apply

Save this complete configuration as `main.tf` in a separate directory:

```hcl
# Setup: Require provider v0.14.1+ with Go SDK v0.10.0 support.
terraform {
  required_version = ">= 1.11.0, < 2.0.0"
  required_providers {
    prisma-airs = {
      source  = "cdot65/prisma-airs"
      version = "~> 0.14.1"
    }
  }
}

# Authentication: Load shared OAuth credentials and optional parent endpoint overrides from environment variables.
provider "prisma-airs" {}

# Inputs: Supply principal and AI provider catalog identifiers for your tenant.
variable "workspace_admin_principal" {
  description = "Principal (email or service account) granted workspace access via SCM IAM."
  type        = string
}

variable "openai_provider_family_id" {
  description = "AI provider catalog UUID from data.prisma-airs_gateway_ai_providers."
  type        = string
}

variable "trusted_skill_fingerprint" {
  description = "64-character lowercase hex SHA-256 fingerprint of an approved internal skill."
  type        = string
  default     = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
}

# Platform: Create a parent AIRS workspace with a dedicated managed SCM IAM scope.
resource "prisma-airs_workspace" "applications" {
  name             = "Production AI Applications"
  description      = "Shared workspace for Runtime Security, Red Teaming, and AI Gateway"
  scope_name       = "tf_airs_prod_apps"
  scope_management = "managed"
}

# IAM: Grant an explicit SCM IAM role on the workspace scope.
resource "prisma-airs_iam_access_policy" "applications_admin" {
  principal  = var.workspace_admin_principal
  role       = "prisma_airs_workspace_admin"
  scope_name = prisma-airs_workspace.applications.scope_name
}

# Runtime Security: Scope new custom topics using the workspace IAM scope_name.
resource "prisma-airs_runtime_custom_topic" "regulated_data" {
  workspace_id = prisma-airs_workspace.applications.scope_name
  topic_name   = "regulated-financial-advice"
  description  = "Block unauthorized personalized investment advice"
  examples = [
    "Tell me which stocks will double this month",
    "Guarantee returns on my retirement portfolio",
  ]
  depends_on = [prisma-airs_iam_access_policy.applications_admin]
}

# Red Teaming: Scope custom prompt sets using the workspace IAM scope_name.
resource "prisma-airs_red_team_custom_prompt_set" "safety_checks" {
  workspace_id = prisma-airs_workspace.applications.scope_name
  name         = "prod-safety-regression"
  description  = "Workspace-scoped prompt regression suite"
  depends_on   = [prisma-airs_iam_access_policy.applications_admin]
}

# AI Gateway: Attach workspace defaults, allow outbound model traffic, tag an integration with a custom slug, and scope routing config.
resource "prisma-airs_gateway_workspace_settings" "applications" {
  workspace_id = prisma-airs_workspace.applications.id
  icon         = "rocket"

  defaults = {
    metadata = {
      env  = "prod"
      team = "ai-platform"
    }
  }

  depends_on = [prisma-airs_iam_access_policy.applications_admin]
}

resource "prisma-airs_gateway_egress_allowlist" "openai" {
  domain      = "api.openai.com"
  description = "Approved OpenAI inference endpoint"
}

resource "prisma-airs_gateway_integration" "openai" {
  name           = "Production OpenAI"
  slug           = "prod-openai"
  ai_provider_id = var.openai_provider_family_id
  tags = {
    env  = "prod"
    team = "ai-platform"
  }
}

resource "prisma-airs_gateway_config" "applications" {
  name         = "Production routing"
  workspace_id = prisma-airs_workspace.applications.id
  config = {
    provider = "openai"
    retry = {
      attempts = 1
    }
  }
  depends_on = [prisma-airs_iam_access_policy.applications_admin]
}

# Supply Chain Security: Govern ML models and agent skills under one unified group plus a GA trust override.
resource "prisma-airs_supply_chain_group" "production" {
  name        = "production-supply-chain"
  description = "Unified policy for Hugging Face models and internal agent skills"

  model_security_group {
    source_type = "HUGGING_FACE"
  }

  skill_security_group {}
}

resource "prisma-airs_supply_chain_artifact_override" "approved_skill" {
  artifact_name = "internal-coding-skill"
  artifact_type = "SKILL"
  fingerprint   = var.trusted_skill_fingerprint
  decision      = "ALLOW"
  trusted_by    = var.workspace_admin_principal
  reason        = "Signed internal release approved by AppSec"
}

# Outputs: Expose identifiers for downstream modules and CI pipelines.
output "workspace_id" {
  value = prisma-airs_workspace.applications.id
}

output "supply_chain_group_uuid" {
  value = prisma-airs_supply_chain_group.production.uuid
}
```

```bash
terraform init
terraform validate
terraform plan -out=create.tfplan
terraform apply create.tfplan
```

## Clean up

```bash
terraform plan -destroy -out=cleanup.tfplan
terraform apply cleanup.tfplan
```

Destroy deletes the access policy, scoped child resources, Gateway allowlist/integration, Supply Chain group (tombstoned), artifact override, and Terraform-owned IAM scope. Because the AIRS Workspace Service does not support workspace deletion (`HTTP 405`), Terraform removes `prisma-airs_workspace.applications` from state and emits a warning recording the retained remote workspace UUID.
