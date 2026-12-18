# Configuration

Use one OAuth identity per provider configuration. Credentials are shared across Platform & Workspaces, AI Runtime Security, AI Gateway, AI Supply Chain Security, and AI Red Teaming clients; API endpoint overrides remain service-specific.

## Environment configuration

```hcl
# Authentication: Use the selected tenant credentials for this provider configuration.
provider "prisma-airs" {}
```

Set `PANW_MGMT_CLIENT_ID`, `PANW_MGMT_CLIENT_SECRET`, and `PANW_MGMT_TSG_ID` through your secret manager. See [Authentication](authentication.md) for setup and permission requirements.

## Explicit configuration

```hcl
# Inputs: Supply environment-specific values; load sensitive values from your secret store.
variable "airs_client_id" {
  type = string
}

variable "airs_client_secret" {
  type      = string
  sensitive = true
}

variable "airs_tsg_id" {
  type = string
}

# Authentication: Use the selected tenant credentials for this provider configuration.
provider "prisma-airs" {
  client_id     = var.airs_client_id
  client_secret = var.airs_client_secret
  tsg_id        = var.airs_tsg_id
}
```

Explicit attributes override the corresponding environment variables. The provider accepts top-level `token_endpoint`, `workspace_service_endpoint`, and `iam_endpoint` overrides alongside optional `runtime`, `red_team`, `gateway`, and `supply_chain` blocks. Leave overrides unset to use SDK defaults; the [configuration reference](../reference/provider-configuration.md) lists their exact names.

## Separate tenants

Use provider aliases and explicit credentials for a second tenant:

```hcl
# Inputs: Supply environment-specific values; load sensitive values from your secret store.
variable "second_client_id" {
  type = string
}

variable "second_client_secret" {
  type      = string
  sensitive = true
}

variable "second_tsg_id" {
  type = string
}

# Authentication: Use the selected tenant credentials for this provider configuration.
provider "prisma-airs" {
  alias         = "second"
  client_id     = var.second_client_id
  client_secret = var.second_client_secret
  tsg_id        = var.second_tsg_id
}

# Model group: Organize models; onboarding and scans are separate operations.
resource "prisma-airs_supply_chain_model_security_group" "second" {
  provider    = prisma-airs.second
  name        = "second-tenant-models"
  source_type = "HUGGING_FACE"
}
```

Pass aliases explicitly into modules. Verify the second tenant's entitlement before applying Supply Chain Security resources.
