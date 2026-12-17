# prisma-airs_iam_access_policies schema

Exact data source attributes for the updated provider. See [Provider reference](../index.md) for lifecycle guides and imports.

Lists SCM IAM access policies (/iam/v1/access_policies) with optional server-side role/principal filters and client-side scope_name PRN filtering.

Presence flags describe the schema. Lifecycle guides specify validation rules, defaults, update behavior, and replacement conditions.

## Attributes

| Attribute | Type | Presence | Sensitive | Description |
| --- | --- | --- | --- | --- |
| `items` | `list(object)` | computed | — | Matching SCM IAM access policies. |
| `principal` | `string` | optional | — | Optional principal email or identifier filter passed to the API. |
| `role` | `string` | optional | — | Optional SCM IAM role slug filter passed to the API. |
| `scope_name` | `string` | optional | — | Optional SCM IAM scope name filter matched against prn:<tsg_id>::::<scope_name>. |
| `total_count` | `number` | computed | — | Number of returned matching access policies. |

### Attributes.items

| Attribute | Type | Presence | Sensitive | Description |
| --- | --- | --- | --- | --- |
| `id` | `string` | computed | — | Access policy identifier. |
| `principal` | `string` | computed | — | Assigned principal. |
| `principal_display_name` | `string` | computed | — | Principal display name when reported. |
| `principal_type` | `string` | computed | — | Principal type when reported. |
| `resource` | `string` | computed | — | Target resource PRN. |
| `role` | `string` | computed | — | Assigned role slug. |
