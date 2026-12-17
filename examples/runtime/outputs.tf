output "custom_topic_id" {
  description = "UUID of the created Runtime custom topic."
  value       = prisma-airs_runtime_custom_topic.financial_advice.topic_id
}

output "directional_profile_id" {
  description = "Current revision UUID of the directional Runtime security profile."
  value       = prisma-airs_runtime_security_profile.directional_agent.profile_id
}

output "directional_profile_revision" {
  description = "Revision number of the directional Runtime security profile."
  value       = prisma-airs_runtime_security_profile.directional_agent.revision
}

output "available_dlp_profile_names" {
  description = "Existing DLP profiles visible in the tenant."
  value       = [for p in data.prisma-airs_runtime_dlp_profiles.catalog.items : p.profile_name]
}

output "runtime_api_key" {
  description = "One-time Runtime API key secret when deployment_auth_code is supplied."
  value       = length(prisma-airs_runtime_api_key.app_scanner) > 0 ? prisma-airs_runtime_api_key.app_scanner[0].api_key : null
  sensitive   = true
}
