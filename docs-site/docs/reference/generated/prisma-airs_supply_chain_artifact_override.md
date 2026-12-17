# prisma-airs_supply_chain_artifact_override schema

Exact resource attributes for the updated provider. See [Provider reference](../index.md) for lifecycle guides and imports.

Manages a GA Supply Chain artifact trust override (for example allowing a verified skill fingerprint). Overrides are immutable after creation; edits replace the override.

Presence flags describe the schema. Lifecycle guides specify validation rules, defaults, update behavior, and replacement conditions.

## Attributes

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
