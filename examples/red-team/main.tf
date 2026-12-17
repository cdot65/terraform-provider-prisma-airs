# Setup: Provider v0.14.0+ for workspace-scoped AI Red Teaming.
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

# Custom Prompt Set: Scoped via SCM IAM scope_name (never pass a Workspace Service UUID).
resource "prisma-airs_red_team_custom_prompt_set" "adversarial" {
  workspace_id = var.workspace_scope_name
  name         = "${var.name_prefix}-adversarial-prompts"
  description  = "Workspace-scoped adversarial prompt regression container"
}

# Native REST Target: Registers an OpenAI-compatible chat endpoint with bearer auth.
resource "prisma-airs_red_team_target" "rest_chat" {
  workspace_id = var.workspace_scope_name
  name         = "${var.name_prefix}-rest-chat"

  rest {
    api_endpoint = var.rest_api_endpoint

    request_headers = {
      "Content-Type" = "application/json"
    }

    request_body = {
      model = var.rest_model
      messages = [
        {
          role    = "user"
          content = "{INPUT}"
        }
      ]
      max_tokens = 256
    }

    response_body = {
      choices = [
        {
          message = {
            content = "{RESPONSE}"
          }
        }
      ]
    }

    response_key = "content"
  }

  headers_auth {
    headers = {
      Authorization = "Bearer ${var.rest_api_key}"
    }
  }
}

# Native OpenAI Target (opt-in): Uses built-in OpenAI target contract.
resource "prisma-airs_red_team_target" "openai_model" {
  count = var.enable_openai_target ? 1 : 0

  workspace_id = var.workspace_scope_name
  name         = "${var.name_prefix}-openai"

  openai {
    api_key      = var.openai_api_key
    api_endpoint = "https://api.openai.com/v1/chat/completions"
    model_name   = "gpt-4o-mini"
  }
}

# Python Adapter (Draft by default): Manage custom adapter code and secret variables safely.
resource "prisma-airs_red_team_adapter" "custom_agent" {
  workspace_id                = var.workspace_scope_name
  name                        = "${var.name_prefix}-agent-adapter"
  description                 = "Custom Red Team Python adapter saved as DRAFT without broker execution"
  script                      = file("${path.module}/adapter.py")
  validate                    = false
  network_broker_channel_uuid = var.network_broker_channel_uuid != "" ? var.network_broker_channel_uuid : null

  variables = {
    TARGET_ENDPOINT = {
      type  = "VAR"
      value = var.rest_api_endpoint
    }
    API_KEY = {
      type  = "SECRET"
      value = var.rest_api_key
    }
  }
}

# Adapter-backed Target (opt-in after validating adapter through a Network Broker channel).
resource "prisma-airs_red_team_target" "adapter_target" {
  count = var.enable_adapter_target ? 1 : 0

  workspace_id                = var.workspace_scope_name
  name                        = "${var.name_prefix}-adapter-target"
  api_endpoint_type           = "NETWORK_BROKER"
  network_broker_channel_uuid = var.network_broker_channel_uuid

  adapter {
    uuid = prisma-airs_red_team_adapter.custom_agent.id
  }
}

# Discovery: Read workspace-scoped adapters without executing scripts.
data "prisma-airs_red_team_adapters" "workspace" {
  workspace_id = var.workspace_scope_name
  depends_on   = [prisma-airs_red_team_adapter.custom_agent]
}

data "prisma-airs_red_team_adapter" "custom_agent" {
  id           = prisma-airs_red_team_adapter.custom_agent.id
  workspace_id = var.workspace_scope_name
}
