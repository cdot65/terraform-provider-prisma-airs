variable "name_prefix" {
  description = "Short unique prefix applied to Red Team resource names."
  type        = string
  default     = "tf-redteam"
}

variable "workspace_scope_name" {
  description = "AIRS workspace SCM IAM scope_name (for example prisma-airs_workspace.<name>.scope_name or \"workspace_default\"). Passing a Workspace UUID returns HTTP 404."
  type        = string
  default     = "workspace_default"
}

variable "rest_api_endpoint" {
  description = "HTTPS chat completion endpoint for the REST Red Team target."
  type        = string
  default     = "https://app.example.com/v1/chat/completions"
}

variable "rest_model" {
  description = "Model identifier included in the REST target request payload."
  type        = string
  default     = "gpt-4o-mini"
}

variable "rest_api_key" {
  description = "API key sent in the Authorization header for the REST target."
  type        = string
  sensitive   = true
}

variable "enable_openai_target" {
  description = "Set true with openai_api_key to register a native OpenAI Red Team target."
  type        = bool
  default     = false
}

variable "openai_api_key" {
  description = "OpenAI API key when enable_openai_target is true."
  type        = string
  sensitive   = true
  default     = ""
}

variable "network_broker_channel_uuid" {
  description = "Optional existing Network Broker channel UUID for validating adapters."
  type        = string
  default     = ""
}

variable "enable_adapter_target" {
  description = "Set true once the adapter is ACTIVE to attach an adapter-backed target."
  type        = bool
  default     = false
}
