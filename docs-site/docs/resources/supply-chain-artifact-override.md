# prisma-airs_supply_chain_artifact_override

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

See the [exact schema reference](../reference/generated/prisma-airs_supply_chain_artifact_override.md) and [`prisma-airs_supply_chain_artifact_overrides`](../data-sources/supply-chain-artifact-overrides.md).
