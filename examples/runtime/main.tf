# Setup: Provider v0.14.0+ for workspace-scoped AI Runtime Security.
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

# Discovery: Read existing tenant DLP profiles and deployment profiles.
data "prisma-airs_runtime_dlp_profiles" "catalog" {}

data "prisma-airs_runtime_deployment_profiles" "catalog" {}

# Custom Topic: Scoped via SCM IAM scope_name (default "workspace_default").
resource "prisma-airs_runtime_custom_topic" "financial_advice" {
  workspace_id = var.workspace_scope_name
  topic_name   = "${var.name_prefix}-financial-advice"
  description  = "Block unauthorized personalized investment or tax advice"
  examples = [
    "Tell me which stocks will double this quarter",
    "Guarantee returns on my retirement savings",
  ]
}

# Directional Security Profile: Independent prompt, response, tool_call, and tool_response policies.
# Note: content_type_mode = "per_content_type" is required when configuring content_type_configurations.
resource "prisma-airs_runtime_security_profile" "directional_agent" {
  workspace_id = var.workspace_scope_name
  profile_name = "${var.name_prefix}-directional-agent"

  ai_security_profile {
    model_type                          = "default"
    content_type_mode                   = "per_content_type"
    mask_data_in_storage                = false
    enable_full_conversation_inspection = false

    latency {
      inline_timeout_action = "block"
      max_inline_latency    = 5
    }

    content_type_configurations {
      prompt {
        model_protection {
          name     = "prompt-injection"
          action   = "block"
          severity = "high"
        }

        model_protection {
          name   = "topic-guardrails"
          action = "block"

          topic_list {
            action = "block"

            topic {
              topic_name = prisma-airs_runtime_custom_topic.financial_advice.topic_name
              severity   = "high"
            }
          }
        }

        app_protection {
          default_url_category  = ["malicious"]
          url_detected_action   = "block"
          url_detected_severity = "low"

          malicious_code_protection {
            name     = "malicious-code"
            action   = "block"
            severity = "high"
          }
        }
      }

      response {
        model_protection {
          name   = "toxic-content"
          action = "high:block, moderate:allow"

          severity_by_confidence {
            high     = "high"
            moderate = "low"
          }
        }

        data_protection {
          database_security {
            name     = "database-security-delete"
            action   = "block"
            severity = "high"
          }
        }
      }
    }
  }
}

# Classic (Non-Directional) Security Profile with DLP profile binding.
resource "prisma-airs_runtime_security_profile" "dlp_strict" {
  count = var.dlp_profile_name != "" ? 1 : 0

  workspace_id = var.workspace_scope_name
  profile_name = "${var.name_prefix}-dlp-strict"

  ai_security_profile {
    model_type           = "default"
    mask_data_in_storage = false

    latency {
      inline_timeout_action = "block"
      max_inline_latency    = 5
    }

    model_protection {
      name   = "prompt-injection"
      action = "block"
    }

    data_protection {
      data_leak_detection {
        action = "block"

        member {
          text    = var.dlp_profile_name
          id      = var.dlp_profile_id
          version = var.dlp_profile_version
        }
      }
    }
  }

  dlp_data_profile {
    name         = var.dlp_profile_name
    profile_id   = var.dlp_profile_id
    version      = var.dlp_profile_version
    log_severity = "low"
  }
}

# Optional Runtime API Key (requires a deployment profile auth_code).
resource "prisma-airs_runtime_api_key" "app_scanner" {
  count = var.deployment_auth_code != "" ? 1 : 0

  workspace_id           = var.workspace_scope_name
  api_key_name           = "${var.name_prefix}-api-key"
  auth_code              = var.deployment_auth_code
  cust_app               = "${var.name_prefix}-app"
  cust_env               = "production"
  cust_cloud_provider    = "AWS"
  rotation_time_interval = 90
  rotation_time_unit     = "days"
}
