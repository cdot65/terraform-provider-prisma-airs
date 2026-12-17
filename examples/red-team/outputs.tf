output "prompt_set_uuid" {
  description = "UUID of the workspace-scoped custom prompt set."
  value       = prisma-airs_red_team_custom_prompt_set.adversarial.uuid
}

output "rest_target_uuid" {
  description = "UUID of the registered REST Red Team target."
  value       = prisma-airs_red_team_target.rest_chat.uuid
}

output "adapter_id" {
  description = "UUID of the Red Team Python adapter."
  value       = prisma-airs_red_team_adapter.custom_agent.id
}

output "adapter_status" {
  description = "Lifecycle status of the Red Team adapter (DRAFT or ACTIVE)."
  value       = data.prisma-airs_red_team_adapter.custom_agent.status
}
