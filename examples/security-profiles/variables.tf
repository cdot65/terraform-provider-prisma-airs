# Inputs: Prefix profile names and scope them to a workspace IAM scope_name.
variable "profile_prefix" {
  type        = string
  default     = ""
  description = "Optional prefix for all profile names (useful for testing)"
}

variable "workspace_scope_name" {
  type        = string
  default     = "workspace_default"
  description = "AIRS workspace SCM IAM scope_name (prisma-airs_workspace.<name>.scope_name or \"workspace_default\")."
}
