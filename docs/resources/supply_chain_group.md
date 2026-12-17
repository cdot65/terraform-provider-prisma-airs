---
page_title: "prisma-airs_supply_chain_group (Resource)"
subcategory: "AI Supply Chain Security"
---

# prisma-airs_supply_chain_group Resource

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

Updates issue a single `PATCH` request covering `name`, `description`, and child artifact `CREATE`/`DELETE` operations. New children are created before removed children are deleted so swapping the final child never transiently empties the group. Rule instances under the group are managed individually with [`prisma-airs_supply_chain_group_rule`](https://cdot65.github.io/terraform-provider-prisma-airs/resources/supply-chain-group-rule/).

Destroy tombstones the group and confirms absence or tombstone status on refresh. Tombstoned groups are removed from state on refresh and rejected during import.

## Complete schema

See the [exact schema reference](https://cdot65.github.io/terraform-provider-prisma-airs/reference/generated/prisma-airs_supply_chain_group/) and [`prisma-airs_supply_chain_groups`](https://cdot65.github.io/terraform-provider-prisma-airs/data-sources/supply-chain-groups/).

## Schema

### Attributes

| Attribute | Type | Presence | Sensitive | Description |
| --- | --- | --- | --- | --- |
| `artifact_security_groups` | `list(object)` | computed | — | Server summary of child MODEL and SKILL security groups belonging to this supply chain security group. |
| `created_at` | `string` | computed | — | Creation timestamp. |
| `description` | `string` | optional, computed | — | Description of the supply chain security group. |
| `id` | `string` | computed | — | Terraform resource ID (same as uuid). |
| `name` | `string` | required | — | Name of the supply chain security group. |
| `state` | `string` | computed | — | Lifecycle state of the group (PENDING, ACTIVE). |
| `tsg_id` | `string` | computed | — | Tenant Service Group ID. |
| `updated_at` | `string` | computed | — | Last update timestamp. |
| `uuid` | `string` | computed | — | Supply chain security group UUID. |
| `version` | `number` | computed | — | Server revision number of the group. |

#### Attributes.artifact_security_groups

| Attribute | Type | Presence | Sensitive | Description |
| --- | --- | --- | --- | --- |
| `artifact_sg_uuid` | `string` | computed | — | Child artifact security group UUID. |
| `artifact_type` | `string` | computed | — | Artifact family (MODEL or SKILL). |
| `enabled_rule_count` | `number` | computed | — | Number of active rules on this child group. |
| `source_type` | `string` | computed | — | Source type for the child security group. |
| `state` | `string` | computed | — | Child security group state. |
| `version` | `number` | computed | — | Child security group version. |

### model_security_group

Nesting: `set`.

#### model_security_group

| Attribute | Type | Presence | Sensitive | Description |
| --- | --- | --- | --- | --- |
| `source_type` | `string` | required | — | Model source type (LOCAL, HUGGING_FACE, S3, GCS, AZURE, ARTIFACTORY, GITLAB, ALL). |

### skill_security_group

Nesting: `list`.

#### skill_security_group

| Attribute | Type | Presence | Sensitive | Description |
| --- | --- | --- | --- | --- |
| `source_type` | `string` | optional, computed | — | Skill source type; the service always persists LOCAL. |
