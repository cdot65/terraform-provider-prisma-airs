# prisma-airs_supply_chain_group_rule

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

See the [exact schema reference](../reference/generated/prisma-airs_supply_chain_group_rule.md) for all attributes, types, and presence flags.
