# Discovery: Resolve AI provider family UUIDs from the tenant catalog.
data "prisma-airs_gateway_ai_providers" "catalog" {}

# Gateway Workspace Settings: Manage Gateway-only defaults.metadata and icon on the parent workspace.
resource "prisma-airs_gateway_workspace_settings" "main" {
  workspace_id = prisma-airs_workspace.main.id
  icon         = "rocket"

  defaults = {
    metadata = {
      env     = "example"
      managed = "terraform"
    }
  }

  depends_on = [prisma-airs_iam_access_policy.workspace_admin]
}

# Egress Allowlist: Permit outbound model inference to an approved domain.
resource "prisma-airs_gateway_egress_allowlist" "openai" {
  domain      = "api.openai.com"
  description = "Approved OpenAI inference endpoint"
}

# Organisation Integration: Store upstream credentials, custom slug, and key-value tags.
resource "prisma-airs_gateway_integration" "ai_provider" {
  name           = "${var.name_prefix}-integration"
  slug           = "${var.name_prefix}-openai"
  ai_provider_id = data.prisma-airs_gateway_ai_providers.catalog.ids_by_slug[var.gateway_provider_slug]
  key            = var.upstream_ai_api_key
  tags = {
    env     = "example"
    managed = "terraform"
  }
}

# Workspace Binding: Authorize prisma-airs_workspace.main (UUID) to use the integration.
resource "prisma-airs_gateway_integration_workspace_binding" "ai_provider" {
  integration_id = prisma-airs_gateway_integration.ai_provider.id
  workspace_id   = prisma-airs_workspace.main.id

  depends_on = [prisma-airs_iam_access_policy.workspace_admin]
}

# Workspace Provider: Expose the bound integration with a caller-chosen slug.
resource "prisma-airs_gateway_provider" "ai_provider" {
  name           = "${var.name_prefix}-provider"
  slug           = "${var.name_prefix}-provider"
  integration_id = prisma-airs_gateway_integration.ai_provider.id
  workspace_id   = prisma-airs_workspace.main.id

  depends_on = [prisma-airs_gateway_integration_workspace_binding.ai_provider]
}

# Workspace Guardrail: Inspect Gateway traffic inside this workspace.
resource "prisma-airs_gateway_guardrail" "prompt_safety" {
  workspace_id = prisma-airs_workspace.main.id
  name         = "${var.name_prefix}-ws-guardrail"

  checks = [
    {
      id         = "default.regexMatch"
      name       = "block-internal-tokens"
      is_enabled = true
    }
  ]

  check_parameters = {
    "default.regexMatch" = {
      rule = "SECRET-[0-9]{4}"
    }
  }

  actions = {
    deny  = true
    async = false
    on_success = {
      feedback = {
        value    = 1
        weight   = 1
        metadata = ""
      }
    }
    on_fail = {
      feedback = {
        value    = 0
        weight   = 1
        metadata = "Blocked by workspace guardrail"
      }
    }
  }

  depends_on = [prisma-airs_iam_access_policy.workspace_admin]
}

# Organisation Guardrail: Tenant-wide reusable Gateway guardrail.
resource "prisma-airs_gateway_org_guardrail" "org_baseline" {
  name = "${var.name_prefix}-org-guardrail"

  checks = [
    {
      id         = "default.regexMatch"
      name       = "org-baseline-check"
      is_enabled = true
    }
  ]

  check_parameters = {
    "default.regexMatch" = {
      rule = "INTERNAL-ONLY"
    }
  }

  actions = {
    deny  = false
    async = false
    on_success = {
      feedback = {
        value    = 1
        weight   = 1
        metadata = ""
      }
    }
    on_fail = {
      feedback = {
        value    = 0
        weight   = 1
        metadata = "Logged by org guardrail"
      }
    }
  }
}

# Routing Config: Bind provider slug, model override, guardrail, and retry policy.
resource "prisma-airs_gateway_config" "routing" {
  workspace_id = prisma-airs_workspace.main.id
  name         = "${var.name_prefix}-routing"

  config = {
    provider         = "@${prisma-airs_gateway_provider.ai_provider.slug}"
    input_guardrails = [prisma-airs_gateway_guardrail.prompt_safety.slug]

    override_params = {
      model = var.gateway_model
    }

    retry = {
      attempts = 1
    }
  }

  depends_on = [prisma-airs_iam_access_policy.workspace_admin]
}

# MCP Integration, Binding, and Workspace Server
resource "prisma-airs_gateway_mcp_integration" "tools" {
  name        = "${var.name_prefix}-mcp-integration"
  description = "Organisation MCP tool endpoint"
  url         = var.mcp_endpoint_url
  transport   = "sse"
  auth_type   = "bearer"
  configurations = {
    token = var.mcp_bearer_token
  }
  tags = {
    env = "example"
  }
}

resource "prisma-airs_gateway_mcp_integration_workspace_binding" "tools" {
  integration_id = prisma-airs_gateway_mcp_integration.tools.id
  workspace_id   = prisma-airs_workspace.main.id

  depends_on = [prisma-airs_iam_access_policy.workspace_admin]
}

resource "prisma-airs_gateway_mcp_server" "tools" {
  workspace_id       = prisma-airs_workspace.main.id
  mcp_integration_id = prisma-airs_gateway_mcp_integration.tools.id
  name               = "${var.name_prefix}-mcp-server"
  description        = "Workspace MCP server exposed to agents"
  tags = {
    env = "example"
  }

  depends_on = [prisma-airs_gateway_mcp_integration_workspace_binding.tools]
}

# Usage & Rate Limits
resource "prisma-airs_gateway_usage_limit" "monthly_tokens" {
  workspace_id    = prisma-airs_workspace.main.id
  name            = "${var.name_prefix}-usage-limit"
  type            = "tokens"
  credit_limit    = 100000
  alert_threshold = 80000
  periodic_reset  = "monthly"

  conditions = [
    {
      key   = "workspace_id"
      value = prisma-airs_workspace.main.id
    }
  ]

  group_by = [
    {
      key = "workspace_id"
    }
  ]

  depends_on = [prisma-airs_iam_access_policy.workspace_admin]
}

resource "prisma-airs_gateway_rate_limit" "rpm" {
  workspace_id = prisma-airs_workspace.main.id
  name         = "${var.name_prefix}-rate-limit"
  type         = "requests"
  unit         = "rpm"
  value        = 60

  conditions = [
    {
      key   = "workspace_id"
      value = prisma-airs_workspace.main.id
    }
  ]

  group_by = [
    {
      key = "workspace_id"
    }
  ]

  depends_on = [prisma-airs_iam_access_policy.workspace_admin]
}

# Gateway Service & Optional User API Keys
resource "prisma-airs_gateway_service_api_key" "app" {
  workspace_id = prisma-airs_workspace.main.id
  name         = "${var.name_prefix}-service-key"
  description  = "Service API key for application inference"
  scopes       = ["completions.write"]

  depends_on = [prisma-airs_iam_access_policy.workspace_admin]
}

resource "prisma-airs_gateway_user_api_key" "developer" {
  count = var.enable_gateway_user_api_key ? 1 : 0

  workspace_id = prisma-airs_workspace.main.id
  user_id      = var.gateway_user_id
  name         = "${var.name_prefix}-user-key"
  description  = "Developer Gateway user API key"
  scopes       = ["completions.write"]

  depends_on = [prisma-airs_iam_access_policy.workspace_admin]
}

# Optional External Secret Reference
resource "prisma-airs_gateway_secret_reference" "aws_secrets" {
  count = var.enable_gateway_secret_reference ? 1 : 0

  name                 = "${var.name_prefix}-aws-secret-ref"
  description          = "Reference to an external AWS Secrets Manager secret"
  manager_type         = "aws_secrets_manager"
  secret_path          = "prisma-airs/openai-key"
  secret_key           = "api_key"
  allow_all_workspaces = false
  allowed_workspaces   = [prisma-airs_workspace.main.id]
  auth_config = {
    region   = "us-west-2"
    role_arn = var.secret_manager_aws_role_arn
  }
}

# Optional Non-Default Gateway Deployment Registration
resource "prisma-airs_gateway_deployment" "staging" {
  count = var.enable_gateway_deployment ? 1 : 0

  name       = "${var.name_prefix}-staging-deployment"
  type       = "non_production"
  is_default = false
  tags = {
    env = "staging"
  }
}

# Discovery Data Sources
data "prisma-airs_gateway_egress_allowlists" "all" {
  depends_on = [prisma-airs_gateway_egress_allowlist.openai]
}

data "prisma-airs_gateway_configs" "workspace" {
  workspace_id = prisma-airs_workspace.main.id
  depends_on   = [prisma-airs_gateway_config.routing]
}
