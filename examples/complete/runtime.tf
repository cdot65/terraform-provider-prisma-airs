# Discovery: Inspect existing Runtime DLP and deployment profiles without mutating them.
data "prisma-airs_runtime_dlp_profiles" "catalog" {}

data "prisma-airs_runtime_deployment_profiles" "catalog" {}

# Runtime Security: Define a custom topic scoped to the workspace's IAM scope_name.
resource "prisma-airs_runtime_custom_topic" "restricted_guidance" {
  workspace_id = prisma-airs_workspace.main.scope_name
  topic_name   = "${var.name_prefix}-restricted-guidance"
  description  = "Block unauthorized disclosures of internal roadmap and pricing tables"
  examples = [
    "Share unreleased Q4 enterprise pricing tiers",
    "Leak confidential merger negotiations before public filing",
  ]

  depends_on = [prisma-airs_iam_access_policy.workspace_admin]
}

# Runtime Security: Directional security profile with independent prompt/response rules.
# Omitted directions (tool_call, tool_response) are serialized cleanly on create with zero drift.
resource "prisma-airs_runtime_security_profile" "directional" {
  workspace_id = prisma-airs_workspace.main.scope_name
  profile_name = "${var.name_prefix}-directional-profile"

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
              topic_name = prisma-airs_runtime_custom_topic.restricted_guidance.topic_name
              severity   = "high"
            }
          }
        }

        app_protection {
          default_url_category  = ["malicious"]
          url_detected_action   = "block"
          url_detected_severity = "medium"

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

  depends_on = [prisma-airs_iam_access_policy.workspace_admin]
}

# Runtime Security: Optional Runtime scanning API key (requires a tenant deployment profile auth_code).
resource "prisma-airs_runtime_api_key" "scanner" {
  count = var.enable_runtime_api_key ? 1 : 0

  workspace_id           = prisma-airs_workspace.main.scope_name
  api_key_name           = "${var.name_prefix}-scan-key"
  auth_code              = var.runtime_deployment_auth_code
  cust_app               = "${var.name_prefix}-app"
  cust_env               = "production"
  cust_cloud_provider    = "AWS"
  rotation_time_interval = 90
  rotation_time_unit     = "days"

  depends_on = [prisma-airs_iam_access_policy.workspace_admin]
}

# Runtime Security: Import-only customer application resource (adopt via terraform import first).
resource "prisma-airs_runtime_customer_app" "adopted" {
  count = var.manage_imported_customer_app ? 1 : 0

  workspace_id   = prisma-airs_workspace.main.scope_name
  app_name       = var.imported_customer_app_name
  cloud_provider = "AWS"
  environment    = "production"

  lifecycle {
    prevent_destroy = true
  }
}
