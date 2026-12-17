# prisma-airs_supply_chain_artifact_scans schema

Exact data source attributes for the updated provider. See [Provider reference](../index.md) for lifecycle guides and imports.

Reads Supply Chain artifact scans from the Model Security data plane without starting a scan or modifying state.

Presence flags describe the schema. Lifecycle guides specify validation rules, defaults, update behavior, and replacement conditions.

## Attributes

| Attribute | Type | Presence | Sensitive | Description |
| --- | --- | --- | --- | --- |
| `artifact_types` | `list(string)` | optional | — | Optional artifact type filters (MODEL, SKILL). |
| `count_capped` | `bool` | computed | — | Whether total_count was capped by the service (when reported). |
| `end_time` | `string` | optional | — | Optional RFC3339 upper bound timestamp. |
| `fingerprint` | `string` | optional | — | Optional exact 64-character lowercase SHA-256 fingerprint filter. |
| `items` | `list(object)` | computed | — | Artifact scans matching the filter. |
| `limit` | `number` | optional | — | Optional single-page size (1 to 100). When omitted along with skip, all pages are collected. |
| `parent_uuid` | `string` | optional | — | Optional batch parent scan UUID to list child scans. |
| `search_query` | `string` | optional | — | Optional search query matching scan name or UUID. |
| `skip` | `number` | optional | — | Optional nonnegative page offset. |
| `sort_field` | `string` | optional | — | Optional sort field. |
| `sort_order` | `string` | optional | — | Optional sort direction (asc or desc). |
| `start_time` | `string` | optional | — | Optional RFC3339 lower bound timestamp. |
| `statuses` | `list(string)` | optional | — | Optional scan lifecycle status filters (CLASSIFYING, ANALYZING, PARTIALLY_COMPLETED, COMPLETED, FAILED). |
| `total_count` | `number` | computed | — | Total items reported by the server, or count of returned scans. |

### Attributes.items

| Attribute | Type | Presence | Sensitive | Description |
| --- | --- | --- | --- | --- |
| `artifact_type` | `string` | computed | — | Classified artifact type (MODEL or SKILL). |
| `artifact_uuid` | `string` | computed | — | Identified artifact UUID. |
| `artifact_version_uuid` | `string` | computed | — | Identified artifact version UUID. |
| `batch_summary` | `single(object)` | computed | — | Progress summary across child scans for batch parent scans. |
| `channel` | `string` | computed | — | Channel that initiated the scan. |
| `created_at` | `string` | computed | — | Creation timestamp. |
| `duration_seconds` | `number` | computed | — | Scan duration in seconds. |
| `error_message` | `string` | computed | — | Failure message, when the scan failed. |
| `eval_outcome` | `string` | computed | — | Evaluation verdict (PENDING, ALLOWED, BLOCKED, ERROR). |
| `eval_summary` | `single(object)` | computed | — | Summary of rule evaluation counts, when the scan completed. |
| `fingerprint` | `string` | computed | — | Artifact content fingerprint. |
| `name` | `string` | computed | — | Scan display name. |
| `parent_uuid` | `string` | computed | — | Parent batch scan UUID, if part of a batch. |
| `scsg_name` | `string` | computed | — | Evaluating supply chain security group name. |
| `scsg_uuid` | `string` | computed | — | Evaluating supply chain security group UUID. |
| `source_type` | `string` | computed | — | Artifact source type. |
| `status` | `string` | computed | — | Scan lifecycle status. |
| `tsg_id` | `string` | computed | — | Tenant Service Group ID. |
| `updated_at` | `string` | computed | — | Last update timestamp. |
| `uri` | `string` | computed | — | Artifact origin URI. |
| `uuid` | `string` | computed | — | Scan UUID. |

#### Attributes.items.batch_summary

| Attribute | Type | Presence | Sensitive | Description |
| --- | --- | --- | --- | --- |
| `allowed` | `number` | computed | — | Allowed child scans. |
| `blocked` | `number` | computed | — | Blocked child scans. |
| `completed` | `number` | computed | — | Completed child scans. |
| `failed` | `number` | computed | — | Failed child scans. |
| `total` | `number` | computed | — | Total child scans. |

#### Attributes.items.eval_summary

| Attribute | Type | Presence | Sensitive | Description |
| --- | --- | --- | --- | --- |
| `override_applied` | `bool` | computed | — | Whether an artifact trust override decided the verdict. |
| `rules_failed` | `number` | computed | — | Number of failing rules. |
| `rules_passed` | `number` | computed | — | Number of passing rules. |
| `total_rules` | `number` | computed | — | Total evaluated rules. |
