variable "name_prefix" {
  description = "Prefix applied to workspace display names."
  type        = string
  default     = "tf-platform"
}

variable "managed_scope_name" {
  description = "Dedicated SCM IAM scope name created by prisma-airs_workspace.applications."
  type        = string
  default     = "tf_platform_apps_scope"
}

variable "workspace_admin_principal" {
  description = "Principal (service account or email) granted workspace access via SCM IAM."
  type        = string
}

variable "workspace_admin_role" {
  description = "SCM IAM role granted on the workspace scope."
  type        = string
  default     = "superuser"
}

variable "existing_external_scope_name" {
  description = "Optional pre-existing SCM IAM scope name to demonstrate external scope_management."
  type        = string
  default     = ""
}

variable "explicit_prn" {
  description = "Optional explicit Strata PRN (for example prn:<tsg>:::airs_workspace:<uuid>) to bind an IAM access policy directly."
  type        = string
  default     = ""
}
