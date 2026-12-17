---
page_title: "prisma-airs_gateway_egress_allowlist (Resource)"
subcategory: "AI Gateway"
---

# prisma-airs_gateway_egress_allowlist Resource

`prisma-airs_gateway_egress_allowlist` manages an organisation-wide allowed egress domain entry in AI Gateway (`/egress-allowlist` on the admin plane). Available in provider v0.14.0 using published Go SDK v0.10.0.

## Example

```hcl
# Egress allowlist: Permit outbound Gateway requests to an external provider domain.
resource "prisma-airs_gateway_egress_allowlist" "openai" {
  domain      = "api.openai.com"
  description = "Primary OpenAI inference endpoint"
}
```

Both `domain` (1–255 characters) and `description` (up to 500 characters) update in place via `PUT`. Removing a previously configured `description` clears it remotely by sending `description: null`. Egress allowlist entries are organisation-wide and never workspace-scoped.

## Import

```bash
terraform import prisma-airs_gateway_egress_allowlist.openai '<entry-uuid>'
```

## Complete schema

See the [exact egress allowlist schema](https://cdot65.github.io/terraform-provider-prisma-airs/reference/generated/prisma-airs_gateway_egress_allowlist/) and [egress allowlist discovery](https://cdot65.github.io/terraform-provider-prisma-airs/data-sources/gateway-egress-allowlists/).

## Schema

### Attributes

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
