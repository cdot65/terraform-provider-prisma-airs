# prisma-airs_supply_chain_group_rule_instances schema

Exact data source attributes for the updated provider. See [Provider reference](../index.md) for lifecycle guides and imports.

Lists rule instances attached to a unified Supply Chain Security Group (SCSG) so rule_instance_uuid values can be discovered in Terraform and managed with prisma-airs_supply_chain_group_rule.

Presence flags describe the schema. Lifecycle guides specify validation rules, defaults, update behavior, and replacement conditions.

## Attributes

| Attribute | Type | Presence | Sensitive | Description |
| --- | --- | --- | --- | --- |
| `artifact_type` | `string` | optional | — | Optional artifact type filter (MODEL or SKILL). |
| `is_custom` | `bool` | optional | — | Optional filter selecting custom rules (true) or built-in rules (false). |
| `items` | `list(object)` | computed | — | Rule instances attached to the Supply Chain Security Group. |
| `security_rule_uuid` | `string` | optional | — | Optional built-in catalog security rule UUID filter. |
| `state` | `string` | optional | — | Optional rule enforcement state filter (DISABLED, ALLOWING, BLOCKING). |
| `supply_chain_group_uuid` | `string` | required | — | UUID of the Supply Chain Security Group whose rule instances to list. |
| `total_count` | `number` | computed | — | Number of returned rule instances. |

### Attributes.items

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
