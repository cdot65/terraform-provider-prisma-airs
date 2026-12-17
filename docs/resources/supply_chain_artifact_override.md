---
page_title: "prisma-airs_supply_chain_artifact_override (Resource)"
subcategory: "AI Supply Chain Security"
---

# prisma-airs_supply_chain_artifact_override Resource

Manages a GA Supply Chain artifact trust override (`/v1/artifact-overrides`), allowing a verified skill artifact fingerprint to pass policy evaluation.

## Example Usage

```hcl
# Artifact override: Trust a verified internal agent skill by SHA-256 fingerprint.
resource "prisma-airs_supply_chain_artifact_override" "internal_skill" {
  artifact_name = "internal-coding-skill"
  artifact_type = "SKILL"
  fingerprint   = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
  decision      = "ALLOW"
  trusted_by    = "secops@example.com"
  reason        = "Signed internal release verified by AppSec"
}
```

## Import

```bash
terraform import prisma-airs_supply_chain_artifact_override.internal_skill <override-uuid>
```

## Lifecycle

Artifact overrides are immutable after creation; changing any configurable attribute (`artifact_name`, `artifact_type`, `fingerprint`, `decision`, `trusted_by`, `reason`, or `original_scan_uuid`) plans replacement. `artifact_type` defaults to `"SKILL"` and `decision` defaults to `"ALLOW"`.

Destroy deletes the override and verifies absence via `GET /v1/artifact-overrides/{uuid}`. Remote deletion removes the resource from Terraform state on refresh.

## Complete schema

See the [exact schema reference](https://cdot65.github.io/terraform-provider-prisma-airs/reference/generated/prisma-airs_supply_chain_artifact_override/) and [`prisma-airs_supply_chain_artifact_overrides`](https://cdot65.github.io/terraform-provider-prisma-airs/data-sources/supply-chain-artifact-overrides/).

## Schema

### Attributes

| Attribute | Type | Presence | Sensitive | Description |
| --- | --- | --- | --- | --- |
| `artifact_name` | `string` | required | — | Trusted artifact name. Changing this attribute replaces the override. |
| `artifact_type` | `string` | optional, computed | — | Artifact type (currently SKILL). Changing this attribute replaces the override. |
| `created_at` | `string` | computed | — | Creation timestamp. |
| `created_by` | `string` | computed | — | Principal that created the override. |
| `decision` | `string` | optional, computed | — | Override decision (ALLOW). Changing this attribute replaces the override. |
| `fingerprint` | `string` | required | — | Exact 64-character lowercase hex SHA-256 fingerprint of the artifact. |
| `id` | `string` | computed | — | Terraform resource ID (same as uuid). |
| `original_scan_uuid` | `string` | optional | — | Optional UUID of the scan that originally identified the artifact. |
| `reason` | `string` | optional | — | Optional justification for trusting the artifact. |
| `trusted_by` | `string` | required | — | Identity recording trust in this artifact. |
| `tsg_id` | `string` | computed | — | Tenant Service Group ID. |
| `updated_at` | `string` | computed | — | Last update timestamp. |
| `uuid` | `string` | computed | — | Artifact override UUID. |
| `version` | `number` | computed | — | Server revision number of the override. |
