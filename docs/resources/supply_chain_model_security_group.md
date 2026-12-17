---
page_title: "prisma-airs_supply_chain_model_security_group (Resource)"
subcategory: "AI Supply Chain Security"
---

# prisma-airs_supply_chain_model_security_group Resource

Manages a Model Security group in the Prisma AIRS Supply Chain Security API (`/v1/security-groups`). Use this resource for standalone Model Security groups, or use [`prisma-airs_supply_chain_group`](https://cdot65.github.io/terraform-provider-prisma-airs/resources/supply-chain-group/) for unified Supply Chain Security Groups covering both models and agent skills.

## Example Usage

```hcl
# Model Security group: Organize ML models by source type.
resource "prisma-airs_supply_chain_model_security_group" "ml_models" {
  name        = "production-ml-models"
  description = "Security group for production ML models"
  source_type = "HUGGING_FACE"
}
```

## Migrating from `prisma-airs_supply_chain_security_group`

Add a declarative Terraform `moved` block (Terraform 1.8+) to transfer existing state without modifying or recreating the remote group:

```hcl
# Migration: Move existing Model Security group state in place with zero diff.
moved {
  from = prisma-airs_supply_chain_security_group.ml_models
  to   = prisma-airs_supply_chain_model_security_group.ml_models
}

resource "prisma-airs_supply_chain_model_security_group" "ml_models" {
  name        = "production-ml-models"
  description = "Security group for production ML models"
  source_type = "HUGGING_FACE"
}
```

## Import

```bash
terraform import prisma-airs_supply_chain_model_security_group.ml_models <uuid>
```

## Lifecycle

Model Security entitlement is required. Changing `source_type` plans replacement; `name` and `description` update in place, and an explicit empty description clears the observed value. Destroy tombstones the group. Tombstoned groups are removed from state on refresh and rejected during import.

**Upstream companion Supply Chain Security Group behavior**
Creating a standalone group via `/v1/security-groups` causes the Prisma AIRS backend to automatically create a companion wrapper Supply Chain Security Group (SCSG) containing both the `MODEL` child group and an auto-attached `SKILL` child group. Destroying `prisma-airs_supply_chain_model_security_group` tombstones only the `MODEL` child group, leaving the companion wrapper SCSG active with its `SKILL` child. For greenfield deployments that want unified, orphan-free lifecycle management across models and skills, prefer [`prisma-airs_supply_chain_group`](https://cdot65.github.io/terraform-provider-prisma-airs/resources/supply-chain-group/).

## Complete schema

See the [exact schema reference](https://cdot65.github.io/terraform-provider-prisma-airs/reference/generated/prisma-airs_supply_chain_model_security_group/) for all attributes, types, and presence flags.

## Schema

### Attributes

| Attribute | Type | Presence | Sensitive | Description |
| --- | --- | --- | --- | --- |
| `created_at` | `string` | computed | — | Creation timestamp. |
| `description` | `string` | optional, computed | — | Description of the security group. |
| `id` | `string` | computed | — | Terraform resource ID (same as uuid). |
| `name` | `string` | required | — | Name of the security group. |
| `source_type` | `string` | optional, computed | — | Source type (LOCAL, HUGGING_FACE, S3, GCS, AZURE, ARTIFACTORY, GITLAB, ALL). |
| `state` | `string` | computed | — | Group state (PENDING, ACTIVE). |
| `updated_at` | `string` | computed | — | Last update timestamp. |
| `uuid` | `string` | computed | — | The unique identifier of the security group. |
