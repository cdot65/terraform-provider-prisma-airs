# Prisma AIRS workspace lookup

`prisma-airs_workspace` reads safe metadata for a single workspace from the parent AIRS Workspace Service (`/airs/workspace/v1`) by `id` or `exact_name`.

```hcl
# Discovery: Read a workspace by UUID or exact display name.
data "prisma-airs_workspace" "by_id" {
  id = var.workspace_id
}

data "prisma-airs_workspace" "by_name" {
  exact_name = "Application workspace"
}
```

Specify exactly one of `id` or `exact_name`. Returns the workspace UUID, display name, description, IAM scope name, default-workspace indicator, status, tenant ID, timestamps, and creator. Lookups never create, bind, or modify IAM scopes.

See the [exact lookup schema](../reference/generated/data-source-prisma-airs_workspace.md) and [managed workspace guide](../resources/workspace.md).
