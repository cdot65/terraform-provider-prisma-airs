# Unified Supply Chain Security Group (Recommended for greenfield Model Security):
# Creates and destroys cleanly with zero wrapper orphans, and supports multiple model source types.
resource "prisma-airs_supply_chain_group" "ml_models" {
  name        = "${var.group_prefix}ml-models-unified"
  description = "Unified Supply Chain Security Group for Hugging Face and S3 models"

  model_security_group {
    source_type = "HUGGING_FACE"
  }

  model_security_group {
    source_type = "S3"
  }
}

# Discover MODEL rule instances attached to the unified group directly in Terraform.
data "prisma-airs_supply_chain_group_rule_instances" "model_rules" {
  supply_chain_group_uuid = prisma-airs_supply_chain_group.ml_models.uuid
  artifact_type           = "MODEL"
}

# Enforce blocking on the first discovered MODEL rule instance (restores original_state on destroy).
resource "prisma-airs_supply_chain_group_rule" "enforce_first_model_rule" {
  count = var.manage_model_rule ? 1 : 0

  supply_chain_group_uuid = prisma-airs_supply_chain_group.ml_models.uuid
  rule_instance_uuid      = data.prisma-airs_supply_chain_group_rule_instances.model_rules.items[0].uuid
  state                   = "BLOCKING"
}

# Standalone Model Security Groups (/v1/security-groups):
# Replaces deprecated prisma-airs_supply_chain_security_group (migrate in place with moved {}).
resource "prisma-airs_supply_chain_model_security_group" "hugging_face" {
  name        = "${var.group_prefix}hugging-face-models"
  description = "Standalone security group for monitoring Hugging Face models"
  source_type = "HUGGING_FACE"
}

resource "prisma-airs_supply_chain_model_security_group" "custom_models" {
  name        = "${var.group_prefix}custom-trained-models"
  description = "Standalone security group for internally-trained models"
  source_type = "LOCAL"
}
