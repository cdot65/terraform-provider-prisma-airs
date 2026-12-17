# Naming & ownership
variable "name_prefix" {
  description = "Short unique prefix applied to created resources to avoid collisions in shared tenants."
  type        = string
  default     = "tf-complete"
}

variable "workspace_scope_name" {
  description = "Dedicated SCM IAM scope name created and owned by prisma-airs_workspace.main."
  type        = string
  default     = "tf_complete_airs_ws"
}

variable "workspace_admin_principal" {
  description = "Service account or user email granted workspace access via SCM IAM (for example service-account@<tsg>.iam.panserviceaccount.com)."
  type        = string
}

variable "workspace_admin_role" {
  description = "SCM IAM role granted on the workspace scope."
  type        = string
  default     = "superuser"
}

# AI Gateway inputs
variable "gateway_provider_slug" {
  description = "AI provider catalog slug from data.prisma-airs_gateway_ai_providers (for example open-ai or anthropic)."
  type        = string
  default     = "open-ai"
}

variable "gateway_model" {
  description = "Model identifier enforced by the Gateway routing configuration."
  type        = string
  default     = "gpt-4o-mini"
}

variable "upstream_ai_api_key" {
  description = "Upstream AI model provider API key stored in the Gateway integration."
  type        = string
  sensitive   = true
}

variable "mcp_endpoint_url" {
  description = "HTTPS endpoint URL for the organisation MCP integration."
  type        = string
  default     = "https://mcp.example.com/sse"
}

variable "mcp_bearer_token" {
  description = "Optional bearer token for the MCP integration."
  type        = string
  sensitive   = true
  default     = "replace-with-mcp-token"
}

variable "gateway_user_id" {
  description = "SCM user UUID required when creating a Gateway user API key."
  type        = string
  default     = ""
}

variable "enable_gateway_user_api_key" {
  description = "Set true with a valid gateway_user_id to create prisma-airs_gateway_user_api_key."
  type        = bool
  default     = false
}

variable "enable_gateway_secret_reference" {
  description = "Set true with valid external secret manager credentials to create prisma-airs_gateway_secret_reference."
  type        = bool
  default     = false
}

variable "secret_manager_aws_role_arn" {
  description = "AWS IAM role ARN for the external secret reference when enabled."
  type        = string
  sensitive   = true
  default     = "arn:aws:iam::123456789012:role/prisma-airs-secrets"
}

variable "enable_gateway_deployment" {
  description = "Set true to register a non-default Gateway deployment."
  type        = bool
  default     = false
}

# AI Runtime Security inputs
variable "enable_runtime_api_key" {
  description = "Set true with a valid runtime_deployment_auth_code to create prisma-airs_runtime_api_key."
  type        = bool
  default     = false
}

variable "runtime_deployment_auth_code" {
  description = "Deployment profile auth_code (discoverable via data.prisma-airs_runtime_deployment_profiles)."
  type        = string
  sensitive   = true
  default     = ""
}

variable "manage_imported_customer_app" {
  description = "Set true only after importing an existing customer app via terraform import."
  type        = bool
  default     = false
}

variable "imported_customer_app_name" {
  description = "Name of the existing Runtime customer application to adopt."
  type        = string
  default     = "existing-runtime-app"
}

# AI Red Teaming inputs
variable "red_team_target_endpoint" {
  description = "HTTPS chat endpoint registered as a native REST Red Team target."
  type        = string
  default     = "https://app.example.com/v1/chat/completions"
}

variable "red_team_target_api_key" {
  description = "Bearer token sent to the Red Team REST target during assessments."
  type        = string
  sensitive   = true
}

variable "red_team_adapter_api_key" {
  description = "Secret variable stored on the draft Red Team Python adapter."
  type        = string
  sensitive   = true
  default     = "replace-with-adapter-secret"
}

variable "enable_adapter_target" {
  description = "Set true with an active adapter and Network Broker channel to attach an adapter-backed Red Team target."
  type        = bool
  default     = false
}

variable "network_broker_channel_uuid" {
  description = "Optional existing Network Broker channel UUID for validating adapters."
  type        = string
  default     = ""
}

# AI Supply Chain Security inputs
variable "trusted_skill_fingerprint" {
  description = "64-character lowercase hex SHA-256 fingerprint of an approved internal skill."
  type        = string
  default     = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
}

variable "manage_scsg_rule" {
  description = "Set true to enforce a discovered SKILL rule instance on the unified Supply Chain Security Group."
  type        = bool
  default     = true
}

# Legacy AgentGuard Skill Scanning preview (optional)
variable "enable_legacy_skill_scanning" {
  description = "Set true only for tenants using legacy AgentGuard Skill Scanning endpoints (PANW_SKILL_SCANNING_*)."
  type        = bool
  default     = false
}

variable "legacy_skill_tenant_id" {
  description = "Legacy Skill Scanning tenant ID."
  type        = string
  default     = "example-tenant-id"
}

variable "legacy_skill_support_account_id" {
  description = "Support account ID for legacy Skill Scanning instance onboarding."
  type        = string
  default     = "123456"
}

variable "legacy_skill_rule_uuid" {
  description = "Catalog rule UUID for legacy prisma-airs_supply_chain_skill_scanning_rule."
  type        = string
  default     = "00000000-0000-4000-8000-000000000001"
}
