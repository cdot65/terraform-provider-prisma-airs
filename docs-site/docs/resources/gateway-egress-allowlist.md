# AI Gateway egress allowlist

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

See the [exact egress allowlist schema](../reference/generated/prisma-airs_gateway_egress_allowlist.md) and [egress allowlist discovery](../data-sources/gateway-egress-allowlists.md).
