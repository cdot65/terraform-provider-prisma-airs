---
page_title: "prisma-airs_supply_chain_artifact_overrides (Data Source)"
subcategory: "AI Supply Chain Security"
---

# prisma-airs_supply_chain_artifact_overrides Data Source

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

See the [exact schema reference](https://cdot65.github.io/terraform-provider-prisma-airs/reference/generated/prisma-airs_supply_chain_artifact_overrides/) for all filter arguments and returned fields.

## Schema

### Attributes

| Attribute | Type | Presence | Sensitive | Description |
| --- | --- | --- | --- | --- |
| `artifact_name` | `string` | optional | — | Optional exact or substring artifact name filter. |
| `artifact_type` | `string` | optional | — | Optional artifact type filter (SKILL). |
| `fingerprint` | `string` | optional | — | Optional 64-character lowercase SHA-256 fingerprint filter. |
| `items` | `list(object)` | computed | — | Artifact trust overrides matching the filter. |
| `q` | `string` | optional | — | Optional free-text search query across artifact name and trusted_by. |
| `sort_dir` | `string` | optional | — | Sort direction (asc or desc). |
| `sort_field` | `string` | optional | — | Sort field (artifact_name, trusted_by, created_at). |
| `total_count` | `number` | computed | — | Number of returned artifact overrides. |
| `trusted_by` | `string` | optional | — | Optional trusting-identity filter. |

#### Attributes.items

| Attribute | Type | Presence | Sensitive | Description |
| --- | --- | --- | --- | --- |
| `artifact_name` | `string` | computed | — | Trusted artifact name. |
| `artifact_type` | `string` | computed | — | Artifact type. |
| `created_at` | `string` | computed | — | Creation timestamp. |
| `created_by` | `string` | computed | — | Creator identity. |
| `decision` | `string` | computed | — | Override decision. |
| `fingerprint` | `string` | computed | — | Artifact SHA-256 fingerprint. |
| `original_scan_uuid` | `string` | computed | — | Optional originating scan UUID. |
| `reason` | `string` | computed | — | Optional justification. |
| `trusted_by` | `string` | computed | — | Trusting identity. |
| `tsg_id` | `string` | computed | — | Tenant Service Group ID. |
| `updated_at` | `string` | computed | — | Last update timestamp. |
| `uuid` | `string` | computed | — | Artifact override UUID. |
| `version` | `number` | computed | — | Override version. |
