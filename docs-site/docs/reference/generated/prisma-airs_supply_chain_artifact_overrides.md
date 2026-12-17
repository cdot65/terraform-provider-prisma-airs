# prisma-airs_supply_chain_artifact_overrides schema

Exact data source attributes for the updated provider. See [Provider reference](../index.md) for lifecycle guides and imports.

Lists GA Supply Chain artifact trust overrides.

Presence flags describe the schema. Lifecycle guides specify validation rules, defaults, update behavior, and replacement conditions.

## Attributes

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

### Attributes.items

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
