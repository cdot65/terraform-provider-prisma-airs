variable "group_prefix" {
  type        = string
  default     = "tf-modelsec-"
  description = "Optional prefix for all group names (useful for testing)."
}

variable "manage_model_rule" {
  type        = bool
  default     = true
  description = "Set true to manage a discovered MODEL rule instance on prisma-airs_supply_chain_group.ml_models."
}
