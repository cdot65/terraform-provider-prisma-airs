# prisma-airs_supply_chain_artifacts

Reads scanned Supply Chain artifacts (`MODEL` or `SKILL`) from the Model Security data plane (`/v1/artifacts`) without modifying state or starting scans.

## Example Usage

```hcl
# Discovery: List scanned skill artifacts with allowed latest verdicts.
data "prisma-airs_supply_chain_artifacts" "skills" {
  artifact_type           = "SKILL"
  latest_version_outcomes = ["ALLOWED"]
  limit                   = 50
}

output "skill_artifact_names" {
  value = [for a in data.prisma-airs_supply_chain_artifacts.skills.items : a.name]
}
```

## Lifecycle

`artifact_type` (`MODEL` or `SKILL`) is required by the service. When both `limit` and `skip` are omitted, Terraform collects all pages automatically (continuing past capped totals when `count_capped` is true). Supplying `limit` or `skip` returns that single API page and reports `count_capped`.

## Complete schema

See the [exact schema reference](../reference/generated/prisma-airs_supply_chain_artifacts.md) for all filter arguments and returned fields.
