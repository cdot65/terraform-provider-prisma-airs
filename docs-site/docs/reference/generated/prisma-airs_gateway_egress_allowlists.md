# prisma-airs_gateway_egress_allowlists schema

Exact data source attributes for the updated provider. See [Provider reference](../index.md) for lifecycle guides and imports.

Lists organisation-wide AI Gateway egress domain allowlist entries (/egress-allowlist).

Presence flags describe the schema. Lifecycle guides specify validation rules, defaults, update behavior, and replacement conditions.

## Attributes

| Attribute | Type | Presence | Sensitive | Description |
| --- | --- | --- | --- | --- |
| `current_page` | `number` | optional | — | One-based page index (default 1). |
| `items` | `list(object)` | computed | — | Returned egress allowlist entries. |
| `page_size` | `number` | optional | — | Results per page (1-100; default 100). |
| `search` | `string` | optional | — | Optional domain search filter (1-255 characters). |
| `total_count` | `number` | computed | — | Total matching entries reported by Gateway. |

### Attributes.items

| Attribute | Type | Presence | Sensitive | Description |
| --- | --- | --- | --- | --- |
| `created_at` | `string` | computed | — | Creation timestamp. |
| `created_by` | `string` | computed | — | Creator identifier. |
| `description` | `string` | computed | — | Entry description, or null. |
| `domain` | `string` | computed | — | Allowed egress domain. |
| `id` | `string` | computed | — | Entry UUID. |
| `last_updated_at` | `string` | computed | — | Last update timestamp. |
| `organisation_id` | `string` | computed | — | Organisation UUID. |
| `status` | `string` | computed | — | Remote lifecycle status. |
