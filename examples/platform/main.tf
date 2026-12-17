# Setup: Provider v0.14.0+ with parent Platform & Workspaces resources.
terraform {
  required_version = ">= 1.11.0, < 2.0.0"

  required_providers {
    prisma-airs = {
      source  = "cdot65/prisma-airs"
      version = "~> 0.14.0"
    }
  }
}

# Authentication: Load PANW_MGMT_CLIENT_ID, PANW_MGMT_CLIENT_SECRET, and PANW_MGMT_TSG_ID from environment.
provider "prisma-airs" {}

# Managed Workspace: Terraform creates the workspace, creates a dedicated SCM IAM scope,
# and binds airs_workspace -> workspace.id. Destroy unbinds/deletes the owned IAM scope.
resource "prisma-airs_workspace" "applications" {
  name             = "${var.name_prefix}-apps"
  description      = "Shared workspace for AI Gateway, Runtime Security, and Red Teaming"
  scope_name       = var.managed_scope_name
  scope_management = "managed"
}

# External Workspace (opt-in): Attach a workspace to an IAM scope managed outside Terraform.
resource "prisma-airs_workspace" "shared_external" {
  count = var.existing_external_scope_name != "" ? 1 : 0

  name             = "${var.name_prefix}-shared"
  description      = "Workspace attached to a pre-existing externally owned IAM scope"
  scope_name       = var.existing_external_scope_name
  scope_management = "external"
}

# IAM Access Policy (Workspace Scope): Grant workspace access to an automation service account.
resource "prisma-airs_iam_access_policy" "apps_admin" {
  principal  = var.workspace_admin_principal
  role       = var.workspace_admin_role
  scope_name = prisma-airs_workspace.applications.scope_name
}

# IAM Access Policy (Explicit PRN, opt-in): Grant role on an explicit Strata PRN.
resource "prisma-airs_iam_access_policy" "explicit_prn" {
  count = var.explicit_prn != "" ? 1 : 0

  principal = var.workspace_admin_principal
  role      = var.workspace_admin_role
  resource  = var.explicit_prn
}

# Discovery: Read single workspace, list tenant workspaces, and inspect IAM access policies.
data "prisma-airs_workspace" "applications" {
  id = prisma-airs_workspace.applications.id
}

data "prisma-airs_workspaces" "all" {
  depends_on = [prisma-airs_workspace.applications]
}

data "prisma-airs_iam_access_policies" "apps" {
  scope_name = prisma-airs_workspace.applications.scope_name
  depends_on = [prisma-airs_iam_access_policy.apps_admin]
}
