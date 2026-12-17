# Platform & Workspaces Example

Demonstrates parent-level Prisma AIRS workspace and SCM IAM lifecycle management in provider `v0.14.0+`:

- `prisma-airs_workspace` (`managed` dedicated IAM scope + optional `external` scope)
- `prisma-airs_iam_access_policy` (scoped to `scope_name`, plus optional explicit `prn`)
- `data.prisma-airs_workspace`, `data.prisma-airs_workspaces`, `data.prisma-airs_iam_access_policies`

## Passing Workspace Identifiers to Child Domains

| Product Domain | Output to Use as `workspace_id` |
| --- | --- |
| AI Gateway (`prisma-airs_gateway_*`) | `prisma-airs_workspace.applications.id` (UUID) |
| AI Runtime Security (`prisma-airs_runtime_*`) | `prisma-airs_workspace.applications.scope_name` (or `"workspace_default"`) |
| AI Red Teaming (`prisma-airs_red_team_*`) | `prisma-airs_workspace.applications.scope_name` (or `"workspace_default"`) |

## Migrating from Deprecated `prisma-airs_gateway_workspace`

Use a declarative `moved` block (Terraform 1.8+) to move existing state with zero remote changes:

```hcl
moved {
  from = prisma-airs_gateway_workspace.applications
  to   = prisma-airs_workspace.applications
}
```

## Usage

```bash
cp terraform.tfvars.example terraform.tfvars
terraform init
terraform validate
terraform plan -out=platform.tfplan
terraform apply platform.tfplan
```
