# prisma-airs_supply_chain_groups

Lists unified Supply Chain Security Groups (SCSGs) and their rule and source-type rollups.

## Example Usage

```hcl
# Discovery: List all Supply Chain Security Groups matching a prefix.
data "prisma-airs_supply_chain_groups" "production" {
  search_query = "production"
  sort_field   = "name"
  sort_dir     = "asc"
}

output "supply_chain_group_ids" {
  value = [for g in data.prisma-airs_supply_chain_groups.production.items : g.uuid]
}
```

## Complete schema

See the [exact schema reference](../reference/generated/prisma-airs_supply_chain_groups.md) for all filter arguments and returned fields.
