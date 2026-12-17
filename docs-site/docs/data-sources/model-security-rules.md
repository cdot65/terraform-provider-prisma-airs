# prisma-airs_supply_chain_security_rules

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

See the [exact schema reference](../reference/generated/prisma-airs_supply_chain_security_rules.md) for all nested fields, types, and sensitivity flags.
