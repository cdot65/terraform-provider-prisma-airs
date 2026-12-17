# Red Teaming: Create a custom prompt set scoped to the workspace IAM scope_name.
resource "prisma-airs_red_team_custom_prompt_set" "safety_regression" {
  workspace_id = prisma-airs_workspace.main.scope_name
  name         = "${var.name_prefix}-safety-prompts"
  description  = "Workspace-scoped adversarial regression prompt set"

  depends_on = [prisma-airs_iam_access_policy.workspace_admin]
}

# Red Teaming: Register a native REST target scoped to the workspace IAM scope_name.
resource "prisma-airs_red_team_target" "chat_app" {
  workspace_id = prisma-airs_workspace.main.scope_name
  name         = "${var.name_prefix}-chat-app"

  rest {
    api_endpoint = var.red_team_target_endpoint

    request_headers = {
      "Content-Type" = "application/json"
    }

    request_body = {
      model = var.gateway_model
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
      Authorization = "Bearer ${var.red_team_target_api_key}"
    }
  }

  depends_on = [prisma-airs_iam_access_policy.workspace_admin]
}

# Red Teaming: Manage a Python adapter script saved as DRAFT by default (validate = false).
resource "prisma-airs_red_team_adapter" "custom_wrapper" {
  workspace_id                = prisma-airs_workspace.main.scope_name
  name                        = "${var.name_prefix}-adapter"
  description                 = "Custom Python adapter saved in draft mode without execution"
  script                      = file("${path.module}/adapter.py")
  validate                    = false
  network_broker_channel_uuid = var.network_broker_channel_uuid != "" ? var.network_broker_channel_uuid : null

  variables = {
    TARGET_ENDPOINT = {
      type  = "VAR"
      value = var.red_team_target_endpoint
    }
    API_KEY = {
      type  = "SECRET"
      value = var.red_team_adapter_api_key
    }
  }

  depends_on = [prisma-airs_iam_access_policy.workspace_admin]
}

# Red Teaming: Optional adapter-backed target (requires an ACTIVE validated adapter + Network Broker channel).
resource "prisma-airs_red_team_target" "adapter_backed" {
  count = var.enable_adapter_target ? 1 : 0

  workspace_id                = prisma-airs_workspace.main.scope_name
  name                        = "${var.name_prefix}-adapter-target"
  api_endpoint_type           = "NETWORK_BROKER"
  network_broker_channel_uuid = var.network_broker_channel_uuid

  adapter {
    uuid = prisma-airs_red_team_adapter.custom_wrapper.id
  }

  depends_on = [prisma-airs_iam_access_policy.workspace_admin]
}

# Discovery: Read workspace-scoped Red Team adapters.
data "prisma-airs_red_team_adapters" "workspace" {
  workspace_id = prisma-airs_workspace.main.scope_name
  depends_on   = [prisma-airs_red_team_adapter.custom_wrapper]
}

data "prisma-airs_red_team_adapter" "custom_wrapper" {
  id           = prisma-airs_red_team_adapter.custom_wrapper.id
  workspace_id = prisma-airs_workspace.main.scope_name
}
