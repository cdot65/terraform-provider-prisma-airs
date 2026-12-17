output "unified_group_uuid" {
  description = "UUID of the unified Supply Chain Security Group for ML models."
  value       = prisma-airs_supply_chain_group.ml_models.uuid
}

output "security_groups" {
  description = "Standalone Model Security groups."

  value = {
    hugging_face = {
      id    = prisma-airs_supply_chain_model_security_group.hugging_face.uuid
      name  = prisma-airs_supply_chain_model_security_group.hugging_face.name
      state = prisma-airs_supply_chain_model_security_group.hugging_face.state
    }

    custom_models = {
      id    = prisma-airs_supply_chain_model_security_group.custom_models.uuid
      name  = prisma-airs_supply_chain_model_security_group.custom_models.name
      state = prisma-airs_supply_chain_model_security_group.custom_models.state
    }
  }
}

output "rule_count" {
  description = "Total MODEL security rules in the tenant catalog."
  value       = length(data.prisma-airs_supply_chain_security_rules.all.rules)
}

output "discovered_model_rule_instances" {
  description = "Count of MODEL rule instances attached to the unified group."
  value       = data.prisma-airs_supply_chain_group_rule_instances.model_rules.total_count
}
