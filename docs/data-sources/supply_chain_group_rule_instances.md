---
page_title: "prisma-airs_supply_chain_group_rule_instances (Data Source)"
subcategory: "AI Supply Chain Security"
---

# prisma-airs_supply_chain_group_rule_instances Data Source

Lists rule instances attached to a unified Supply Chain Security Group (`prisma-airs_supply_chain_group`), allowing you to discover `rule_instance_uuid` values directly in Terraform for use with [`prisma-airs_supply_chain_group_rule`](https://cdot65.github.io/terraform-provider-prisma-airs/resources/supply-chain-group-rule/).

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

See the [exact schema reference](https://cdot65.github.io/terraform-provider-prisma-airs/reference/generated/prisma-airs_supply_chain_group_rule_instances/) for all filter arguments and returned fields.

## Schema

### Attributes

| Attribute | Type | Presence | Sensitive | Description |
| --- | --- | --- | --- | --- |
| `artifact_type` | `string` | optional | — | Optional artifact type filter (MODEL or SKILL). |
| `is_custom` | `bool` | optional | — | Optional filter selecting custom rules (true) or built-in rules (false). |
| `items` | `list(object)` | computed | — | Rule instances attached to the Supply Chain Security Group. |
| `security_rule_uuid` | `string` | optional | — | Optional built-in catalog security rule UUID filter. |
| `state` | `string` | optional | — | Optional rule enforcement state filter (DISABLED, ALLOWING, BLOCKING). |
| `supply_chain_group_uuid` | `string` | required | — | UUID of the Supply Chain Security Group whose rule instances to list. |
| `total_count` | `number` | computed | — | Number of returned rule instances. |

#### Attributes.items

| Attribute | Type | Presence | Sensitive | Description |
| --- | --- | --- | --- | --- |
| `artifact_type` | `string` | computed | — | Artifact family governed by this rule instance (MODEL or SKILL). |
| `created_at` | `string` | computed | — | Creation timestamp. |
| `custom_rule_uuid` | `string` | computed | — | Custom rule UUID, when backed by a custom rule. |
| `field_values` | `map(list(string))` | computed | — | Current custom rule field values keyed by field attribute name. |
| `rule_name` | `string` | computed | — | Display name of the underlying security rule, when reported. |
| `security_group_uuid` | `string` | computed | — | UUID of the child artifact security group owning this rule instance. |
| `security_rule_uuid` | `string` | computed | — | Catalog security rule UUID, when backed by a built-in rule. |
| `state` | `string` | computed | — | Current rule enforcement state (DISABLED, ALLOWING, BLOCKING). |
| `tsg_id` | `string` | computed | — | Tenant Service Group ID. |
| `updated_at` | `string` | computed | — | Last update timestamp. |
| `uuid` | `string` | computed | — | Rule instance UUID (pass as rule_instance_uuid to prisma-airs_supply_chain_group_rule). |
