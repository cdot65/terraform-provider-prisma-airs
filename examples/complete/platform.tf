# Platform: Create a parent AIRS workspace with a dedicated managed SCM IAM scope.
# Remember the product-plane identifier distinction:
#   - AI Gateway resources take prisma-airs_workspace.main.id (Workspace UUID)
#   - AI Runtime Security & AI Red Teaming resources take prisma-airs_workspace.main.scope_name (IAM scope)
resource "prisma-airs_workspace" "main" {
  name             = "${var.name_prefix}-workspace"
  description      = "Unified Prisma AIRS workspace managed by Terraform"
  scope_name       = var.workspace_scope_name
  scope_management = "managed"
}

# IAM: Grant the automation principal access on the newly created workspace scope.
# Workspace-scoped child resources depend on this policy so Terraform creates children
# after access is granted and destroys them before revoking access.
resource "prisma-airs_iam_access_policy" "workspace_admin" {
  principal  = var.workspace_admin_principal
  role       = var.workspace_admin_role
  scope_name = prisma-airs_workspace.main.scope_name
}

# Discovery: Read back workspace metadata and tenant IAM access policies.
data "prisma-airs_workspace" "main" {
  id = prisma-airs_workspace.main.id
}

data "prisma-airs_workspaces" "all" {
  depends_on = [prisma-airs_workspace.main]
}

data "prisma-airs_iam_access_policies" "workspace" {
  scope_name = prisma-airs_workspace.main.scope_name
  depends_on = [prisma-airs_iam_access_policy.workspace_admin]
}
