---
page_title: "prisma-airs_supply_chain_security_rules (Data Source)"
subcategory: "AI Supply Chain Security"
---

# prisma-airs_supply_chain_security_rules Data Source

Reads the catalog of Supply Chain / Model Security rules from the Prisma AIRS Model Security API, optionally filtered by artifact type (`MODEL` or `SKILL`), snapshot generation, source type, or search query.

## Example Usage

```hcl
# Discovery: Read all rules or filter to a specific artifact family.
data "prisma-airs_supply_chain_security_rules" "all" {}

data "prisma-airs_supply_chain_security_rules" "skill_rules" {
  artifact_type = "SKILL"
}

# Outputs: Expose results for the next configuration or application step.
output "rule_count" {
  value = length(data.prisma-airs_supply_chain_security_rules.all.rules)
}

output "skill_rule_names" {
  value = [for r in data.prisma-airs_supply_chain_security_rules.skill_rules.rules : r.name]
}
```

## Argument Reference

- `artifact_type` - (Optional) Filter rules by artifact family (`MODEL` or `SKILL`).
- `generation` - (Optional) Historical rule-catalog snapshot generation.
- `source_type` - (Optional) Compatible source-type filter (`LOCAL`, `HUGGING_FACE`, `S3`, `GCS`, `AZURE`, `ARTIFACTORY`, `GITLAB`, `ALL`).
- `search_query` - (Optional) Search query matching rule name or description.

## Attribute Reference

- `rules` - List of security rules. Each item contains:
    - `uuid` - Rule UUID.
    - `name` - Rule name.
    - `description` - Rule description.
    - `source_type` - Compatible source types (comma-separated).
    - `rule_type` - Rule type (`METADATA`, `ARTIFACT`).
    - `artifact_type` - Artifact family (`MODEL` or `SKILL`), when reported.
    - `default_state` - Default rule state (`DISABLED`, `ALLOWING`, `BLOCKING`).
    - `created_at` - Creation timestamp.

## Complete schema

See the [exact schema reference](https://cdot65.github.io/terraform-provider-prisma-airs/reference/generated/prisma-airs_supply_chain_security_rules/) for all nested fields, types, and sensitivity flags.

## Schema

### Attributes

| Attribute | Type | Presence | Sensitive | Description |
| --- | --- | --- | --- | --- |
| `artifact_type` | `string` | optional | — | Optional artifact type filter (MODEL or SKILL). |
| `generation` | `number` | optional | — | Optional historical rule-catalog snapshot generation. |
| `rules` | `list(object)` | computed | — | List of security rules. |
| `search_query` | `string` | optional | — | Optional search query matching rule name or description. |
| `source_type` | `string` | optional | — | Optional compatible source type filter (LOCAL, HUGGING_FACE, S3, GCS, AZURE, ARTIFACTORY, GITLAB, ALL). |

#### Attributes.rules

| Attribute | Type | Presence | Sensitive | Description |
| --- | --- | --- | --- | --- |
| `artifact_type` | `string` | computed | — | Artifact family for this rule (MODEL or SKILL), when reported. |
| `created_at` | `string` | computed | — | Creation timestamp. |
| `default_state` | `string` | computed | — | Default rule state (DISABLED, ALLOWING, BLOCKING). |
| `description` | `string` | computed | — | Rule description. |
| `name` | `string` | computed | — | Rule name. |
| `rule_type` | `string` | computed | — | Rule type (METADATA, ARTIFACT). |
| `source_type` | `string` | computed | — | Compatible source types (comma-separated). |
| `uuid` | `string` | computed | — | Rule UUID. |
