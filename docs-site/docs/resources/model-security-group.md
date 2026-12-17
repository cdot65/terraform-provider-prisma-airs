# prisma-airs_supply_chain_security_group

:::warning[Deprecated]
Use [`prisma-airs_supply_chain_model_security_group`](supply-chain-model-security-group.md) to manage Model Security groups alongside unified Supply Chain Security Groups ([`prisma-airs_supply_chain_group`](supply-chain-group.md)). Migrate existing state in place with a declarative `moved {}` block and zero remote changes.
:::

Manages a Model Security group in Prisma AIRS Model Security API.

## Example Usage

```hcl
# Model group: Organize models; onboarding and scans are separate operations.
resource "prisma-airs_supply_chain_security_group" "ml_models" {
  name        = "production-ml-models"
  description = "Security group for production ML models"
  source_type = "HUGGING_FACE"
}
```

## Argument Reference

- `name` - (Required) Name of the security group.
- `description` - (Optional) Description of the security group.
- `source_type` - (Optional) Source type for the group. Valid values: `LOCAL`, `HUGGING_FACE`, `S3`, `GCS`, `AZURE`, `ARTIFACTORY`, `GITLAB`, `ALL`.

## Attribute Reference

- `id` - The security group UUID.
- `uuid` - The security group UUID (same as `id`).
- `state` - Current state of the group (`PENDING`, `ACTIVE`).
- `created_at` - Timestamp when the group was created.
- `updated_at` - Timestamp when the group was last updated.

## Import

```bash
terraform import prisma-airs_supply_chain_security_group.ml_models <uuid>
```

## Lifecycle

Model Security entitlement is required. Changing `source_type` plans replacement; omitted descriptions default to an empty string, and explicit empty descriptions clear the observed value. Destroy tombstones the group. Tombstoned groups are removed from state on refresh and rejected during import.

:::note[Upstream companion Supply Chain Security Group behavior]
Creating a group via `/v1/security-groups` causes the Prisma AIRS backend to create a companion wrapper Supply Chain Security Group (SCSG) containing both the `MODEL` child and an auto-attached `SKILL` child. Destroying this resource deletes only the `MODEL` child group, leaving the companion SCSG active. Prefer [`prisma-airs_supply_chain_group`](supply-chain-group.md) for clean unified create/destroy lifecycle management.
:::

## Complete schema

See the [exact schema reference](../reference/generated/prisma-airs_supply_chain_security_group.md) for all nested fields, types, and sensitivity flags.
