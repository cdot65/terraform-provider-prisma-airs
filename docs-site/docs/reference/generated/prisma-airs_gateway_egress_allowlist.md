# prisma-airs_gateway_egress_allowlist schema

Exact resource attributes for the updated provider. See [Provider reference](../index.md) for lifecycle guides and imports.

Manages an organisation-wide AI Gateway egress domain allowlist entry (/egress-allowlist on the admin plane). Removing a configured description clears it remotely via PUT with null.

Presence flags describe the schema. Lifecycle guides specify validation rules, defaults, update behavior, and replacement conditions.

## Attributes

| Attribute | Type | Presence | Sensitive | Description |
| --- | --- | --- | --- | --- |
| `created_at` | `string` | computed | — | Creation timestamp. |
| `created_by` | `string` | computed | — | Creator identifier. |
| `description` | `string` | optional | — | Optional description (up to 500 characters). Removing a previously configured value clears it remotely via PUT with null. |
| `domain` | `string` | required | — | Allowed egress domain or wildcard pattern (1-255 characters). |
| `id` | `string` | computed | — | Egress allowlist entry UUID. |
| `last_updated_at` | `string` | computed | — | Last remote update timestamp. |
| `organisation_id` | `string` | computed | — | Internal organisation UUID owning this entry. |
| `status` | `string` | computed | — | Remote lifecycle status. |
