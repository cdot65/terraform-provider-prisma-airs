# prisma-airs_supply_chain_artifact_scans

Reads Supply Chain artifact scans from the Model Security data plane (`/v1/artifact-scans`) without starting a scan or uploading archives.

## Example Usage

```hcl
# Discovery: Inspect recent completed skill artifact scans.
data "prisma-airs_supply_chain_artifact_scans" "completed_skills" {
  statuses       = ["COMPLETED"]
  artifact_types = ["SKILL"]
  sort_order     = "desc"
  limit          = 25
}

output "completed_skill_scan_count" {
  value = data.prisma-airs_supply_chain_artifact_scans.completed_skills.total_count
}
```

## Lifecycle

When both `limit` and `skip` are omitted, Terraform collects all pages automatically (continuing past capped totals when `count_capped` is true). Supplying `limit` or `skip` returns that single API page and exposes `count_capped`.

## Complete schema

See the [exact schema reference](../reference/generated/prisma-airs_supply_chain_artifact_scans.md) for all filter arguments and returned fields.
