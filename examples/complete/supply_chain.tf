# Supply Chain Security (GA): Unified Supply Chain Security Group governing both
# ML models (Hugging Face + S3) and agent skills under one lifecycle.
resource "prisma-airs_supply_chain_group" "unified" {
  name        = "${var.name_prefix}-supply-chain-group"
  description = "Unified Supply Chain policy for ML models and agent skills"

  model_security_group {
    source_type = "HUGGING_FACE"
  }

  model_security_group {
    source_type = "S3"
  }

  skill_security_group {}
}

# Discover SKILL rule instances attached to the unified group directly in Terraform.
data "prisma-airs_supply_chain_group_rule_instances" "skill_rules" {
  supply_chain_group_uuid = prisma-airs_supply_chain_group.unified.uuid
  artifact_type           = "SKILL"
}

# Enforce blocking on the first discovered SKILL rule instance (restores original_state on destroy).
resource "prisma-airs_supply_chain_group_rule" "enforce_skill_rule" {
  count = var.manage_scsg_rule ? 1 : 0

  supply_chain_group_uuid = prisma-airs_supply_chain_group.unified.uuid
  rule_instance_uuid      = data.prisma-airs_supply_chain_group_rule_instances.skill_rules.items[0].uuid
  state                   = "BLOCKING"
}

# Standalone Model Security Group (/v1/security-groups, replacing deprecated supply_chain_security_group).
resource "prisma-airs_supply_chain_model_security_group" "standalone_models" {
  name        = "${var.name_prefix}-standalone-model-sg"
  description = "Standalone Hugging Face Model Security group"
  source_type = "HUGGING_FACE"
}

# GA Artifact Trust Override for an approved internal agent skill.
resource "prisma-airs_supply_chain_artifact_override" "trusted_skill" {
  artifact_name = "${var.name_prefix}-approved-skill"
  artifact_type = "SKILL"
  fingerprint   = var.trusted_skill_fingerprint
  decision      = "ALLOW"
  trusted_by    = var.workspace_admin_principal
  reason        = "Signed internal agent skill verified by AppSec"
}

# Discovery Data Sources (GA Supply Chain)
data "prisma-airs_supply_chain_groups" "all" {
  depends_on = [prisma-airs_supply_chain_group.unified]
}

data "prisma-airs_supply_chain_security_rules" "skill_catalog" {
  artifact_type = "SKILL"
}

data "prisma-airs_supply_chain_artifacts" "skills" {
  artifact_type = "SKILL"
}

data "prisma-airs_supply_chain_artifact_scans" "recent" {
  artifact_types = ["SKILL"]
}

data "prisma-airs_supply_chain_artifact_overrides" "skills" {
  artifact_type = "SKILL"
  depends_on    = [prisma-airs_supply_chain_artifact_override.trusted_skill]
}

# ------------------------------------------------------------------------------
# Legacy AgentGuard Skill Scanning preview resources (opt-in only).
# Requires PANW_SKILL_SCANNING_DATA_ENDPOINT and PANW_SKILL_SCANNING_MGMT_ENDPOINT.
# For new deployments, prefer the GA prisma-airs_supply_chain_* resources above.
# ------------------------------------------------------------------------------
resource "prisma-airs_supply_chain_skill_scanning_instance" "legacy" {
  count = var.enable_legacy_skill_scanning ? 1 : 0

  tenant_id          = var.legacy_skill_tenant_id
  support_account_id = var.legacy_skill_support_account_id
  created_by         = var.workspace_admin_principal
  iam_controlled     = true
  registration_details = {
    region = "us-west-2"
  }
}

resource "prisma-airs_supply_chain_skill_scanning_rule" "legacy" {
  count = var.enable_legacy_skill_scanning ? 1 : 0

  rule_uuid  = var.legacy_skill_rule_uuid
  state      = "BLOCKING"
  depends_on = [prisma-airs_supply_chain_skill_scanning_instance.legacy]
}

resource "prisma-airs_supply_chain_skill_scanning_override" "legacy" {
  count = var.enable_legacy_skill_scanning ? 1 : 0

  skill_name  = "${var.name_prefix}-legacy-skill"
  fingerprint = var.trusted_skill_fingerprint
  trusted_by  = var.workspace_admin_principal
  reason      = "Legacy AgentGuard preview trust override"
  depends_on  = [prisma-airs_supply_chain_skill_scanning_instance.legacy]
}
