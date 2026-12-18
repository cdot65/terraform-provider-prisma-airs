# prisma-airs_gateway_workspace_settings schema

Exact resource attributes for the updated provider. See [Provider reference](../index.md) for lifecycle guides and imports.

Manages AI Gateway-only workspace settings (defaults, icon, rate_limits, and usage_limits) for a parent AIRS workspace created by prisma-airs_workspace. Destroying this resource clears only the settings it managed without archiving the workspace or modifying IAM scopes.

Presence flags describe the schema. Lifecycle guides specify validation rules, defaults, update behavior, and replacement conditions.

## Attributes

| Attribute | Type | Presence | Sensitive | Description |
| --- | --- | --- | --- | --- |
| `defaults` | `single(object)` | optional | — | Owns the complete default config selection and metadata object. Removing a previously configured object clears those fields. Unreadable allow_config_override is not supported. |
| `icon` | `string` | optional | — | Gateway workspace icon. Removing a previously configured value clears it without altering the parent workspace name. |
| `id` | `string` | computed | — | AIRS workspace UUID matching workspace_id. |
| `last_updated_at` | `string` | computed | — | Last update timestamp reported by AI Gateway. |
| `rate_limits` | `list(object)` | optional | — | Owns the complete workspace rate-policy collection. Empty or removed collections clear the previously managed policies. |
| `slug` | `string` | computed | — | Server-assigned AI Gateway workspace slug. |
| `status` | `string` | computed | — | Remote AI Gateway workspace lifecycle status. |
| `usage_limits` | `list(object)` | optional | — | Owns the complete workspace usage-policy collection (the service permits one policy). Empty or removed collections clear its associations; hidden backing-record deletion is not asserted. |
| `workspace_id` | `string` | required | — | AIRS workspace UUID (for example prisma-airs_workspace.<name>.id) whose Gateway-specific settings are managed. |

### Attributes.defaults

| Attribute | Type | Presence | Sensitive | Description |
| --- | --- | --- | --- | --- |
| `config_id` | `string` | optional | — | Existing default config UUID. Use references rather than embedded credentials. |
| `metadata` | `dynamic` | optional | — | Native HCL metadata object. Embedded credential fields are rejected. |

### Attributes.rate_limits

| Attribute | Type | Presence | Sensitive | Description |
| --- | --- | --- | --- | --- |
| `type` | `string` | required | — | Measurement type, for example requests. |
| `unit` | `string` | required | — | Rate unit, for example rpm. |
| `value` | `number` | required | — | Nonnegative integer rate. |

### Attributes.usage_limits

| Attribute | Type | Presence | Sensitive | Description |
| --- | --- | --- | --- | --- |
| `alert_threshold` | `number` | optional | — | Optional nonnegative alert threshold; zero is explicit. |
| `credit_limit` | `number` | required | — | Nonnegative usage allowance. |
| `next_usage_reset_at` | `string` | optional | — | Optional next reset timestamp in RFC 3339 format. |
| `periodic_reset` | `string` | optional | — | Optional reset cadence, such as monthly or weekly. |
| `periodic_reset_days` | `number` | optional | — | Optional positive custom reset interval in days. |
| `type` | `string` | required | — | Usage measurement type, for example tokens. |
