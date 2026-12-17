# Prisma AIRS workspace discovery

`prisma-airs_workspaces` lists workspaces from the parent AIRS Workspace Service (`/airs/workspace/v1`) with optional pagination and name filters.

```hcl
# Discovery: List workspaces matching a name substring.
data "prisma-airs_workspaces" "applications" {
  name  = "Application"
  limit = 50
}
```

Supports optional `limit` (1–100), `offset`, `name` (substring), and `exact_name` filters. Results expose `items` and `total_count`.

See the [exact list schema](../reference/generated/prisma-airs_workspaces.md) and [workspace lookup](workspace.md).
