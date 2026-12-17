variable "name_prefix" {
  description = "Short unique prefix applied to Runtime Security resource names."
  type        = string
  default     = "tf-runtime"
}

variable "workspace_scope_name" {
  description = "AIRS workspace SCM IAM scope_name (for example prisma-airs_workspace.<name>.scope_name or \"workspace_default\"). Do not pass a Workspace UUID."
  type        = string
  default     = "workspace_default"
}

variable "dlp_profile_name" {
  description = "Optional existing Runtime DLP profile name (set to create the DLP-bound classic profile)."
  type        = string
  default     = ""
}

variable "dlp_profile_id" {
  description = "Numeric ID of the existing Runtime DLP profile."
  type        = string
  default     = ""
}

variable "dlp_profile_version" {
  description = "Version string of the existing Runtime DLP profile."
  type        = string
  default     = "1"
}

variable "deployment_auth_code" {
  description = "Optional deployment profile auth_code to create prisma-airs_runtime_api_key."
  type        = string
  sensitive   = true
  default     = ""
}
