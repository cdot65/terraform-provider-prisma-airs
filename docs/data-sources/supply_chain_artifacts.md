---
page_title: "prisma-airs_supply_chain_artifacts (Data Source)"
subcategory: "AI Supply Chain Security"
---

# prisma-airs_supply_chain_artifacts Data Source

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

See the [exact schema reference](https://cdot65.github.io/terraform-provider-prisma-airs/reference/generated/prisma-airs_supply_chain_artifacts/) for all filter arguments and returned fields.

## Schema

### Attributes

| Attribute | Type | Presence | Sensitive | Description |
| --- | --- | --- | --- | --- |
| `artifact_type` | `string` | required | — | Required artifact type to list (MODEL or SKILL). |
| `count_capped` | `bool` | computed | — | Whether total_count was capped by the service (when reported). |
| `end_time` | `string` | optional | — | Optional RFC3339 upper bound timestamp. |
| `fingerprint` | `string` | optional | — | Optional exact 64-character lowercase SHA-256 fingerprint filter. |
| `items` | `list(object)` | computed | — | Scanned artifacts matching the filter. |
| `latest_version_channels` | `list(string)` | optional | — | Optional scan-channel filters (UI, SDK, CI_CD, API). |
| `latest_version_outcomes` | `list(string)` | optional | — | Optional verdict filters (PENDING, ALLOWED, BLOCKED, ERROR). |
| `latest_version_source_types` | `list(string)` | optional | — | Optional source-type filters. |
| `limit` | `number` | optional | — | Optional single-page size (1 to 100). When omitted along with skip, all pages are collected. |
| `search_query` | `string` | optional | — | Optional search query matching artifact name. |
| `skip` | `number` | optional | — | Optional nonnegative page offset. |
| `sort_field` | `string` | optional | — | Optional sort field. |
| `sort_order` | `string` | optional | — | Optional sort direction (asc or desc). |
| `start_time` | `string` | optional | — | Optional RFC3339 lower bound timestamp. |
| `total_count` | `number` | computed | — | Total items reported by the server, or count of returned items. |

#### Attributes.items

| Attribute | Type | Presence | Sensitive | Description |
| --- | --- | --- | --- | --- |
| `created_at` | `string` | computed | — | Creation timestamp. |
| `latest_version_channels` | `list(string)` | computed | — | Channels through which the latest version was scanned. |
| `latest_version_fingerprint` | `string` | computed | — | Latest version content fingerprint. |
| `latest_version_outcome` | `string` | computed | — | Latest version evaluation verdict. |
| `latest_version_revision` | `string` | computed | — | Latest version revision. |
| `latest_version_scan_time` | `string` | computed | — | Latest version scan timestamp. |
| `latest_version_source_types` | `list(string)` | computed | — | Source types for the latest version. |
| `latest_version_uuid` | `string` | computed | — | Latest scanned version UUID. |
| `name` | `string` | computed | — | Artifact name. |
| `tsg_id` | `string` | computed | — | Tenant Service Group ID. |
| `updated_at` | `string` | computed | — | Last update timestamp. |
| `uuid` | `string` | computed | — | Artifact UUID. |
