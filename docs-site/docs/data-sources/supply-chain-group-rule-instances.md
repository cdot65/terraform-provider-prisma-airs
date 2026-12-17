# prisma-airs_supply_chain_group_rule_instances

Lists rule instances attached to a unified Supply Chain Security Group (`prisma-airs_supply_chain_group`), allowing you to discover `rule_instance_uuid` values directly in Terraform for use with [`prisma-airs_supply_chain_group_rule`](../resources/supply-chain-group-rule.md).

## Example Usage

```hcl
# Discovery: Look up SKILL rule instances attached to a Supply Chain Security Group.
variable "supply_chain_group_uuid" {
  description = "UUID of the Supply Chain Security Group."
  type        = string
}

data "prisma-airs_supply_chain_group_rule_instances" "skill_rules" {
  supply_chain_group_uuid = var.supply_chain_group_uuid
  artifact_type           = "SKILL"
}

output "skill_rule_instance_ids" {
  value = {
    for r in data.prisma-airs_supply_chain_group_rule_instances.skill_rules.items :
    coalesce(r.rule_name, r.uuid) => r.uuid
  }
}
```

## Complete schema

See the [exact schema reference](../reference/generated/prisma-airs_supply_chain_group_rule_instances.md) for all filter arguments and returned fields.
