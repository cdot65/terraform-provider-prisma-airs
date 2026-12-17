output "gateway_workspace_uuid" {
  description = "Pass this UUID as workspace_id on AI Gateway resources (prisma-airs_gateway_*)."
  value       = prisma-airs_workspace.applications.id
}

output "runtime_and_red_team_workspace_scope" {
  description = "Pass this IAM scope_name as workspace_id on AI Runtime Security and AI Red Teaming resources."
  value       = prisma-airs_workspace.applications.scope_name
}

output "workspace_status" {
  description = "Remote lifecycle status reported by the AIRS Workspace Service."
  value       = data.prisma-airs_workspace.applications.status
}

output "tenant_workspace_count" {
  description = "Total workspaces discovered across the tenant."
  value       = data.prisma-airs_workspaces.all.total_count
}

output "workspace_access_policy_count" {
  description = "Number of IAM access policies bound to the managed workspace scope."
  value       = data.prisma-airs_iam_access_policies.apps.total_count
}
