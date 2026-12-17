---
page_title: "prisma-airs_gateway_egress_allowlists (Data Source)"
subcategory: "AI Gateway"
---

# prisma-airs_gateway_egress_allowlists Data Source

`prisma-airs_gateway_egress_allowlists` lists organisation-wide AI Gateway egress domain allowlist entries (`/egress-allowlist`).

```hcl
# Discovery: Search allowed egress domains.
data "prisma-airs_gateway_egress_allowlists" "openai" {
  search    = "openai"
  page_size = 50
}
```

Supports optional `search`, `page_size` (1–100), and one-based `current_page` parameters. Results expose `items` and `total_count`.

See the [exact list schema](https://cdot65.github.io/terraform-provider-prisma-airs/reference/generated/prisma-airs_gateway_egress_allowlists/) and [egress allowlist resource](https://cdot65.github.io/terraform-provider-prisma-airs/resources/gateway-egress-allowlist/).

## Schema

### Attributes

| Attribute | Type | Presence | Sensitive | Description |
| --- | --- | --- | --- | --- |
| `current_page` | `number` | optional | — | One-based page index (default 1). |
| `items` | `list(object)` | computed | — | Returned egress allowlist entries. |
| `page_size` | `number` | optional | — | Results per page (1-100; default 100). |
| `search` | `string` | optional | — | Optional domain search filter (1-255 characters). |
| `total_count` | `number` | computed | — | Total matching entries reported by Gateway. |

#### Attributes.items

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
