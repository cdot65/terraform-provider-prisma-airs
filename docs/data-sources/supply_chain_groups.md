---
page_title: "prisma-airs_supply_chain_groups (Data Source)"
subcategory: "AI Supply Chain Security"
---

# prisma-airs_supply_chain_groups Data Source

Lists unified Supply Chain Security Groups (SCSGs) and their rule and source-type rollups.

## Example Usage

```hcl
# Discovery: List all Supply Chain Security Groups matching a prefix.
data "prisma-airs_supply_chain_groups" "production" {
  search_query = "production"
  sort_field   = "name"
  sort_dir     = "asc"
}

output "supply_chain_group_ids" {
  value = [for g in data.prisma-airs_supply_chain_groups.production.items : g.uuid]
}
```

## Complete schema

See the [exact schema reference](https://cdot65.github.io/terraform-provider-prisma-airs/reference/generated/prisma-airs_supply_chain_groups/) for all filter arguments and returned fields.

## Schema

### Attributes

| Attribute | Type | Presence | Sensitive | Description |
| --- | --- | --- | --- | --- |
| `items` | `list(object)` | computed | — | Supply chain security groups matching the filter. |
| `search_query` | `string` | optional | — | Optional search query matching group name or description. |
| `sort_dir` | `string` | optional | — | Sort direction (asc or desc). |
| `sort_field` | `string` | optional | — | Sort field (created_at, updated_at, name). |
| `source_types` | `list(string)` | optional | — | Optional MODEL source-type filters. |
| `total_count` | `number` | computed | — | Number of returned supply chain security groups. |

#### Attributes.items

| Attribute | Type | Presence | Sensitive | Description |
| --- | --- | --- | --- | --- |
| `artifact_sg_count` | `number` | computed | — | Number of child artifact security groups. |
| `created_at` | `string` | computed | — | Creation timestamp. |
| `description` | `string` | computed | — | Group description. |
| `enabled_model_rule_count` | `number` | computed | — | Count of enabled MODEL rules. |
| `enabled_skill_rule_count` | `number` | computed | — | Count of enabled SKILL rules. |
| `is_tombstone` | `bool` | computed | — | Whether the group is tombstoned. |
| `model_source_types` | `list(string)` | computed | — | Attached MODEL source types. |
| `name` | `string` | computed | — | Group name. |
| `state` | `string` | computed | — | Lifecycle state. |
| `total_model_rule_count` | `number` | computed | — | Total MODEL rules. |
| `total_skill_rule_count` | `number` | computed | — | Total SKILL rules. |
| `tsg_id` | `string` | computed | — | Tenant Service Group ID. |
| `updated_at` | `string` | computed | — | Last update timestamp. |
| `uuid` | `string` | computed | — | Supply chain security group UUID. |
| `version` | `number` | computed | — | Group version. |
