# prisma-airs_supply_chain_group_rule schema

Exact resource attributes for the updated provider. See [Provider reference](../index.md) for lifecycle guides and imports.

Manages the policy state and optional field values of one rule instance within a Supply Chain Security Group (SCSG). Destroy restores the captured original_state because SCSG rule instances are owned by the group and have no delete endpoint.

Presence flags describe the schema. Lifecycle guides specify validation rules, defaults, update behavior, and replacement conditions.

## Attributes

| Attribute | Type | Presence | Sensitive | Description |
| --- | --- | --- | --- | --- |
| `artifact_type` | `string` | computed | — | Artifact family governed by this rule instance (MODEL or SKILL). |
| `created_at` | `string` | computed | — | Creation timestamp. |
| `custom_rule_uuid` | `string` | computed | — | Custom rule UUID, when backed by a custom rule. |
| `field_values` | `map(list(string))` | optional | — | Optional custom rule field values keyed by field attribute name (for example approved_formats, approved_locations, approved_licenses, deny_orgs, denied_org_models, approved_org_models). Omitting this attribute leaves existing field values unmanaged. |
| `id` | `string` | computed | — | Composite Terraform identity (<supply_chain_group_uuid>/<rule_instance_uuid>). |
| `original_state` | `string` | computed | — | Rule state captured when Terraform adopted this rule instance. Destroy restores this state. |
| `rule_instance_uuid` | `string` | required | — | UUID of the rule instance within the Supply Chain Security Group. |
| `rule_name` | `string` | computed | — | Display name of the underlying security rule, when reported. |
| `security_group_uuid` | `string` | computed | — | UUID of the child artifact security group owning this rule instance. |
| `security_rule_uuid` | `string` | computed | — | Catalog security rule UUID, when backed by a built-in rule. |
| `state` | `string` | required | — | Desired rule enforcement state (DISABLED, ALLOWING, BLOCKING). |
| `supply_chain_group_uuid` | `string` | required | — | UUID of the parent Supply Chain Security Group. |
| `tsg_id` | `string` | computed | — | Tenant Service Group ID. |
| `updated_at` | `string` | computed | — | Last modification timestamp. |
