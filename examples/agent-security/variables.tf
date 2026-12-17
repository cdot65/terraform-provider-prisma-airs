variable "name_prefix" {
  description = "Short unique prefix applied to Supply Chain Agent/Skill security resources."
  type        = string
  default     = "tf-agent-sec"
}

variable "trusted_skill_fingerprint" {
  description = "64-character lowercase hex SHA-256 fingerprint of an approved internal skill."
  type        = string
  default     = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
}

variable "trusted_by" {
  description = "Identity approving the artifact trust override (email or service account)."
  type        = string
}
