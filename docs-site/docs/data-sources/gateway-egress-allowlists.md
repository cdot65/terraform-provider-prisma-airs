# AI Gateway egress allowlist discovery

`prisma-airs_gateway_egress_allowlists` lists organisation-wide AI Gateway egress domain allowlist entries (`/egress-allowlist`).

```hcl
# Discovery: Search allowed egress domains.
data "prisma-airs_gateway_egress_allowlists" "openai" {
  search    = "openai"
  page_size = 50
}
```

Supports optional `search`, `page_size` (1–100), and one-based `current_page` parameters. Results expose `items` and `total_count`.

See the [exact list schema](../reference/generated/prisma-airs_gateway_egress_allowlists.md) and [egress allowlist resource](../resources/gateway-egress-allowlist.md).
