output "supply_chain_group_uuid" {
  description = "UUID of the GA Supply Chain Security Group governing agent skills."
  value       = prisma-airs_supply_chain_group.agent_skills.uuid
}

output "skill_rule_catalog_count" {
  description = "Number of SKILL rules in the tenant catalog."
  value       = length(data.prisma-airs_supply_chain_security_rules.skill_rules.rules)
}

output "skill_rule_instance_ids" {
  description = "Map of rule name to rule_instance_uuid for the agent skill security group."
  value = {
    for r in data.prisma-airs_supply_chain_group_rule_instances.agent_skill_rules.items :
    coalesce(r.rule_name, r.uuid) => r.uuid
  }
}

output "enforced_rule_state" {
  description = "Current enforcement state of the managed SKILL rule instance."
  value       = prisma-airs_supply_chain_group_rule.enforce_skill_policy.state
}

output "artifact_override_uuid" {
  description = "UUID of the trusted SKILL artifact override."
  value       = prisma-airs_supply_chain_artifact_override.approved_internal_skill.uuid
}

output "discovered_skill_artifacts" {
  description = "Count of SKILL artifacts discovered in Supply Chain inventory."
  value       = data.prisma-airs_supply_chain_artifacts.skills.total_count
}

output "discovered_skill_scans" {
  description = "Count of SKILL scans discovered in Supply Chain telemetry."
  value       = data.prisma-airs_supply_chain_artifact_scans.skill_scans.total_count
}
