output "workspace_id" {
  description = "Workspace Service UUID (use for AI Gateway resources)."
  value       = prisma-airs_workspace.main.id
}

output "workspace_scope_name" {
  description = "SCM IAM scope name (use for AI Runtime Security and AI Red Teaming resources)."
  value       = prisma-airs_workspace.main.scope_name
}

output "runtime_profile_id" {
  description = "Current revision UUID of the directional Runtime Security profile."
  value       = prisma-airs_runtime_security_profile.directional.profile_id
}

output "red_team_target_id" {
  description = "UUID of the workspace-scoped Red Team REST target."
  value       = prisma-airs_red_team_target.chat_app.uuid
}

output "gateway_config_id" {
  description = "UUID of the Gateway routing configuration."
  value       = prisma-airs_gateway_config.routing.id
}

output "gateway_service_api_key" {
  description = "One-time Gateway service API key material."
  value       = prisma-airs_gateway_service_api_key.app.key
  sensitive   = true
}

output "supply_chain_group_uuid" {
  description = "UUID of the unified Supply Chain Security Group."
  value       = prisma-airs_supply_chain_group.unified.uuid
}

output "discovered_skill_rule_count" {
  description = "Count of SKILL rule instances attached to the unified Supply Chain Security Group."
  value       = data.prisma-airs_supply_chain_group_rule_instances.skill_rules.total_count
}
