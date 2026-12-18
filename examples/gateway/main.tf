# Setup: Declare provider v0.14.0+ for AI Gateway control-plane management.
terraform {
  required_version = ">= 1.11.0, < 2.0.0"

  required_providers {
    prisma-airs = {
      source  = "cdot65/prisma-airs"
      version = "~> 0.14.0"
    }
  }
}

# Authentication: Load PANW_MGMT_CLIENT_ID, PANW_MGMT_CLIENT_SECRET, and PANW_MGMT_TSG_ID from environment.
provider "prisma-airs" {}

# Inputs: Supply an existing workspace UUID (from prisma-airs_workspace.<name>.id) and nonsecret names.
variable "workspace_id" {
  description = "Existing AIRS Workspace Service UUID (prisma-airs_workspace.<name>.id)."
  type        = string
}

variable "name_prefix" {
  description = "Short unique prefix applied to Gateway resource names."
  type        = string
  default     = "tf-gateway"
}

variable "provider_slug" {
  description = "Catalog slug from data.prisma-airs_gateway_ai_providers (for example open-ai or anthropic)."
  type        = string
  default     = "open-ai"
}

variable "model" {
  description = "Upstream model identifier enforced in routing override_params."
  type        = string
  default     = "gpt-4o-mini"
}

variable "upstream_api_key" {
  description = "Upstream AI provider API key stored in the Gateway integration."
  type        = string
  sensitive   = true
}

variable "enable_mcp" {
  description = "Set true to provision an organisation MCP integration, workspace binding, and workspace MCP server."
  type        = bool
  default     = false
}

variable "mcp_endpoint_url" {
  description = "HTTPS endpoint URL for the MCP integration when enable_mcp is true."
  type        = string
  default     = "https://mcp.example.com/sse"
}

variable "mcp_bearer_token" {
  description = "Bearer token for the MCP integration when enable_mcp is true."
  type        = string
  sensitive   = true
  default     = ""
}

# Discovery: Resolve AI provider family UUIDs without managing catalog entries.
data "prisma-airs_gateway_ai_providers" "catalog" {}

# Workspace Settings: Configure Gateway-only defaults.metadata and icon on the parent workspace.
resource "prisma-airs_gateway_workspace_settings" "application" {
  workspace_id = var.workspace_id
  icon         = "rocket"

  defaults = {
    metadata = {
      env     = "development"
      managed = "terraform"
    }
  }
}

# Egress Allowlist: Authorize outbound calls to the upstream model API domain.
resource "prisma-airs_gateway_egress_allowlist" "upstream" {
  domain      = var.provider_slug == "anthropic" ? "api.anthropic.com" : "api.openai.com"
  description = "Approved upstream AI inference domain"
}

# Organisation Integration: Store credentials, custom slug, and key-value tags outside routing.
resource "prisma-airs_gateway_integration" "application" {
  name           = "${var.name_prefix}-integration"
  slug           = "${var.name_prefix}-${var.provider_slug}"
  ai_provider_id = data.prisma-airs_gateway_ai_providers.catalog.ids_by_slug[var.provider_slug]
  key            = var.upstream_api_key
  tags = {
    env     = "development"
    managed = "terraform"
  }
}

# Workspace Binding: Authorize the target workspace UUID to use the integration.
resource "prisma-airs_gateway_integration_workspace_binding" "application" {
  integration_id = prisma-airs_gateway_integration.application.id
  workspace_id   = var.workspace_id
}

# Workspace Provider: Expose the integration with a caller-chosen immutable slug.
resource "prisma-airs_gateway_provider" "application" {
  name           = "${var.name_prefix}-provider"
  slug           = "${var.name_prefix}-provider"
  integration_id = prisma-airs_gateway_integration.application.id
  workspace_id   = var.workspace_id

  depends_on = [prisma-airs_gateway_integration_workspace_binding.application]
}

# Workspace Guardrail: Enforce Gateway input/output checks inside this workspace.
resource "prisma-airs_gateway_guardrail" "safety" {
  workspace_id = var.workspace_id
  name         = "${var.name_prefix}-guardrail"

  checks = [
    {
      id         = "default.regexMatch"
      name       = "block-sensitive-markers"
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
}

# Organisation Guardrail: Tenant-wide reusable Gateway guardrail.
resource "prisma-airs_gateway_org_guardrail" "baseline" {
  name = "${var.name_prefix}-org-guardrail"

  checks = [
    {
      id         = "default.regexMatch"
      name       = "org-audit-check"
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

# Routing Configuration: Combine provider slug, guardrail, model override, and retry policy.
resource "prisma-airs_gateway_config" "application" {
  name         = "${var.name_prefix}-routing"
  workspace_id = var.workspace_id

  config = {
    provider         = "@${prisma-airs_gateway_provider.application.slug}"
    input_guardrails = [prisma-airs_gateway_guardrail.safety.slug]

    override_params = {
      model = var.model
    }

    retry = {
      attempts = 1
    }
  }
}

# Usage & Rate Limits: Cap monthly token consumption and per-minute request throughput.
resource "prisma-airs_gateway_usage_limit" "tokens" {
  workspace_id    = var.workspace_id
  name            = "${var.name_prefix}-usage-limit"
  type            = "tokens"
  credit_limit    = 100000
  alert_threshold = 80000
  periodic_reset  = "monthly"

  conditions = [
    {
      key   = "workspace_id"
      value = var.workspace_id
    }
  ]

  group_by = [
    {
      key = "workspace_id"
    }
  ]
}

resource "prisma-airs_gateway_rate_limit" "requests" {
  workspace_id = var.workspace_id
  name         = "${var.name_prefix}-rate-limit"
  type         = "requests"
  unit         = "rpm"
  value        = 60

  conditions = [
    {
      key   = "workspace_id"
      value = var.workspace_id
    }
  ]

  group_by = [
    {
      key = "workspace_id"
    }
  ]
}

# Service API Key: Issue a scoped credential for application inference calls.
resource "prisma-airs_gateway_service_api_key" "application" {
  workspace_id = var.workspace_id
  name         = "${var.name_prefix}-service-key"
  description  = "Service API key for Gateway inference"
  scopes       = ["completions.write"]
}

# Optional MCP Integration, Binding, and Workspace Server
resource "prisma-airs_gateway_mcp_integration" "tools" {
  count = var.enable_mcp ? 1 : 0

  name        = "${var.name_prefix}-mcp"
  description = "Organisation MCP tool integration"
  url         = var.mcp_endpoint_url
  transport   = "sse"
  auth_type   = "bearer"
  configurations = {
    token = var.mcp_bearer_token
  }
  tags = {
    env = "development"
  }
}

resource "prisma-airs_gateway_mcp_integration_workspace_binding" "tools" {
  count = var.enable_mcp ? 1 : 0

  integration_id = prisma-airs_gateway_mcp_integration.tools[0].id
  workspace_id   = var.workspace_id
}

resource "prisma-airs_gateway_mcp_server" "tools" {
  count = var.enable_mcp ? 1 : 0

  workspace_id       = var.workspace_id
  mcp_integration_id = prisma-airs_gateway_mcp_integration.tools[0].id
  name               = "${var.name_prefix}-mcp-server"
  description        = "Workspace MCP server"
  tags = {
    env = "development"
  }

  depends_on = [prisma-airs_gateway_mcp_integration_workspace_binding.tools]
}

# Discovery: Inspect workspace routing configs and organisation egress allowlists.
data "prisma-airs_gateway_configs" "workspace" {
  workspace_id = var.workspace_id
  depends_on   = [prisma-airs_gateway_config.application]
}

data "prisma-airs_gateway_egress_allowlists" "all" {
  depends_on = [prisma-airs_gateway_egress_allowlist.upstream]
}

# Outputs
output "config_id" {
  value = prisma-airs_gateway_config.application.id
}

output "config_version_id" {
  value = prisma-airs_gateway_config.application.version_id
}

output "provider_slug" {
  value = prisma-airs_gateway_provider.application.slug
}

output "service_api_key" {
  value     = prisma-airs_gateway_service_api_key.application.key
  sensitive = true
}
