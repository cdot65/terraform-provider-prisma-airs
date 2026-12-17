# prisma-airs_supply_chain_group

Manages a unified Supply Chain Security Group (SCSG) in Prisma AIRS (`/v1/supply-chain-security-groups`), attaching one or more Model Security child groups (`model_security_group`) and/or an Agent Skill Security child group (`skill_security_group`).

## Example Usage

```hcl
# Supply Chain Security Group: Govern ML models and agent skills together.
resource "prisma-airs_supply_chain_group" "production" {
  name        = "production-supply-chain"
  description = "Unified policy for production models and agent skills"

  model_security_group {
    source_type = "HUGGING_FACE"
  }

  model_security_group {
    source_type = "S3"
  }

  skill_security_group {}
}
```

## Import

```bash
terraform import prisma-airs_supply_chain_group.production <scsg-uuid>
```

## Lifecycle

At least one `model_security_group` or `skill_security_group` block is required. At most one `skill_security_group` block is allowed per group, and the service always stores `source_type = "LOCAL"` for skill children.

Updates issue a single `PATCH` request covering `name`, `description`, and child artifact `CREATE`/`DELETE` operations. New children are created before removed children are deleted so swapping the final child never transiently empties the group. Rule instances under the group are managed individually with [`prisma-airs_supply_chain_group_rule`](supply-chain-group-rule.md).

Destroy tombstones the group and confirms absence or tombstone status on refresh. Tombstoned groups are removed from state on refresh and rejected during import.

## Complete schema

See the [exact schema reference](../reference/generated/prisma-airs_supply_chain_group.md) and [`prisma-airs_supply_chain_groups`](../data-sources/supply-chain-groups.md).
