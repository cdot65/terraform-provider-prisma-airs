# Setup: Provider v0.14.0+ for GA Agent & Skill Supply Chain Security.
terraform {
  required_version = ">= 1.11.0, < 2.0.0"

  required_providers {
    prisma-airs = {
      source  = "cdot65/prisma-airs"
      version = "~> 0.14.0"
    }
  }
}

# Authentication: Load PANW_MGMT_CLIENT_ID, PANW_MGMT_CLIENT_SECRET, and PANW_MGMT_TSG_ID from environment.
provider "prisma-airs" {}

# Discovery: Inspect the tenant catalog of SKILL security rules.
data "prisma-airs_supply_chain_security_rules" "skill_rules" {
  artifact_type = "SKILL"
}

# Unified Supply Chain Security Group: Governs agent skills under GA Supply Chain APIs.
resource "prisma-airs_supply_chain_group" "agent_skills" {
  name        = "${var.name_prefix}-agent-skills"
  description = "GA Supply Chain Security policy for AI agent skills and tool bundles"

  skill_security_group {}
}

# Discover every rule instance auto-provisioned inside the SKILL child security group.
data "prisma-airs_supply_chain_group_rule_instances" "agent_skill_rules" {
  supply_chain_group_uuid = prisma-airs_supply_chain_group.agent_skills.uuid
  artifact_type           = "SKILL"
}

# Enforce BLOCKING on the first discovered SKILL rule instance (or target by rule_name).
# On destroy, Terraform restores original_state cleanly before removing state.
resource "prisma-airs_supply_chain_group_rule" "enforce_skill_policy" {
  supply_chain_group_uuid = prisma-airs_supply_chain_group.agent_skills.uuid
  rule_instance_uuid      = data.prisma-airs_supply_chain_group_rule_instances.agent_skill_rules.items[0].uuid
  state                   = "BLOCKING"
}

# Trust Override: Explicitly allow a vetted internal agent skill by its SHA-256 fingerprint.
resource "prisma-airs_supply_chain_artifact_override" "approved_internal_skill" {
  artifact_name = "${var.name_prefix}-internal-skill"
  artifact_type = "SKILL"
  fingerprint   = var.trusted_skill_fingerprint
  decision      = "ALLOW"
  trusted_by    = var.trusted_by
  reason        = "Signed internal skill reviewed and approved by AppSec"
}

# Read-only Supply Chain Inventory & Telemetry for SKILL artifacts.
data "prisma-airs_supply_chain_artifacts" "skills" {
  artifact_type = "SKILL"
}

data "prisma-airs_supply_chain_artifact_scans" "skill_scans" {
  artifact_types = ["SKILL"]
}

data "prisma-airs_supply_chain_artifact_overrides" "skill_overrides" {
  artifact_type = "SKILL"
  depends_on    = [prisma-airs_supply_chain_artifact_override.approved_internal_skill]
}
