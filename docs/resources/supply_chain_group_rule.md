---
page_title: "prisma-airs_supply_chain_group_rule (Resource)"
subcategory: "AI Supply Chain Security"
---

# prisma-airs_supply_chain_group_rule Resource

Manages the policy state (`DISABLED`, `ALLOWING`, `BLOCKING`) and optional custom `field_values` of a single rule instance within a Supply Chain Security Group (`prisma-airs_supply_chain_group`).

## Example Usage

```hcl
# Group rule: Discover rule instances and enforce blocking with approved formats.
resource "prisma-airs_supply_chain_group" "production" {
  name = "production-supply-chain"

  model_security_group {
    source_type = "HUGGING_FACE"
  }
}

data "prisma-airs_supply_chain_group_rule_instances" "model_rules" {
  supply_chain_group_uuid = prisma-airs_supply_chain_group.production.uuid
  artifact_type           = "MODEL"
}

resource "prisma-airs_supply_chain_group_rule" "approved_formats" {
  supply_chain_group_uuid = prisma-airs_supply_chain_group.production.uuid
  rule_instance_uuid      = data.prisma-airs_supply_chain_group_rule_instances.model_rules.items[0].uuid
  state                   = "BLOCKING"

  field_values = {
    approved_formats = ["safetensors"]
  }
}
```

## Import

Import using `<supply_chain_group_uuid>/<rule_instance_uuid>`:

```bash
terraform import prisma-airs_supply_chain_group_rule.approved_formats '<scsg-uuid>/<rule-instance-uuid>'
```

## Lifecycle

Rule instances are created automatically by the service when child security groups are attached to an SCSG and have no delete endpoint. On creation, Terraform reads the rule instance, records its `original_state`, and applies the desired `state` (and optional `field_values`) via bulk `PATCH`.

Omitting `field_values` leaves existing rule parameters unmanaged; removing a previously configured `field_values` map clears it remotely. On destroy, Terraform restores `original_state` (and any baseline field values captured at adoption) and verifies the restored state before removing state. If the parent group was already deleted (`HTTP 404`), destroy completes cleanly.

## Complete schema

See the [exact schema reference](https://cdot65.github.io/terraform-provider-prisma-airs/reference/generated/prisma-airs_supply_chain_group_rule/) for all attributes, types, and presence flags.

## Schema

### Attributes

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
