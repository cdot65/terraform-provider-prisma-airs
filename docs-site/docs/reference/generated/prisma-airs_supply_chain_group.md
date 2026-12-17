# prisma-airs_supply_chain_group schema

Exact resource attributes for the updated provider. See [Provider reference](../index.md) for lifecycle guides and imports.

Manages a unified Supply Chain Security Group (SCSG) governing Model and/or Agent Skill artifact child security groups.

Presence flags describe the schema. Lifecycle guides specify validation rules, defaults, update behavior, and replacement conditions.

## Attributes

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

### Attributes.artifact_security_groups

| Attribute | Type | Presence | Sensitive | Description |
| --- | --- | --- | --- | --- |
| `artifact_sg_uuid` | `string` | computed | — | Child artifact security group UUID. |
| `artifact_type` | `string` | computed | — | Artifact family (MODEL or SKILL). |
| `enabled_rule_count` | `number` | computed | — | Number of active rules on this child group. |
| `source_type` | `string` | computed | — | Source type for the child security group. |
| `state` | `string` | computed | — | Child security group state. |
| `version` | `number` | computed | — | Child security group version. |

## model_security_group

Nesting: `set`.

### model_security_group

| Attribute | Type | Presence | Sensitive | Description |
| --- | --- | --- | --- | --- |
| `source_type` | `string` | required | — | Model source type (LOCAL, HUGGING_FACE, S3, GCS, AZURE, ARTIFACTORY, GITLAB, ALL). |

## skill_security_group

Nesting: `list`.

### skill_security_group

| Attribute | Type | Presence | Sensitive | Description |
| --- | --- | --- | --- | --- |
| `source_type` | `string` | optional, computed | — | Skill source type; the service always persists LOCAL. |
