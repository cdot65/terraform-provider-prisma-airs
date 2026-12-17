# prisma-airs_supply_chain_artifact_overrides

Lists GA Supply Chain artifact trust overrides from the Model Security management plane (`/v1/artifact-overrides`).

## Example Usage

```hcl
# Discovery: List trusted skill artifact overrides recorded by a security team.
data "prisma-airs_supply_chain_artifact_overrides" "secops" {
  artifact_type = "SKILL"
  trusted_by    = "secops@example.com"
  sort_field    = "created_at"
  sort_dir      = "desc"
}

output "trusted_artifact_count" {
  value = data.prisma-airs_supply_chain_artifact_overrides.secops.total_count
}
```

## Complete schema

See the [exact schema reference](../reference/generated/prisma-airs_supply_chain_artifact_overrides.md) for all filter arguments and returned fields.
