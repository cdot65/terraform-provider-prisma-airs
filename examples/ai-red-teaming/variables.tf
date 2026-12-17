# Inputs: Supply workspace IAM scope_name and environment-specific credentials from your secret store.
variable "workspace_scope_name" {
  type        = string
  default     = "workspace_default"
  description = "AIRS workspace SCM IAM scope_name (prisma-airs_workspace.<name>.scope_name or \"workspace_default\"). Do not pass a Workspace UUID."
}

variable "litellm_api_key" {
  type        = string
  sensitive   = true
  description = "Bearer token for LiteLLM API"
}

variable "worf_api_key" {
  type        = string
  sensitive   = true
  description = "API key for worf (local qwen3) endpoint"
}

variable "bedrock_access_id" {
  type        = string
  sensitive   = true
  description = "AWS access key ID for Bedrock"
}

variable "bedrock_access_secret" {
  type        = string
  sensitive   = true
  description = "AWS secret access key for Bedrock"
}

variable "qwen_api_key" {
  type        = string
  sensitive   = true
  description = "Bearer token for Qwen2.5 endpoint"
}

variable "talkdesk_api_key" {
  type        = string
  sensitive   = true
  description = "API key for Talkdesk proxy endpoint"
}
