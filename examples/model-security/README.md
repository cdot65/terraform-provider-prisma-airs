# Model Security Example

Demonstrates both the recommended unified Supply Chain Security Group (`prisma-airs_supply_chain_group`) and standalone Model Security groups (`prisma-airs_supply_chain_model_security_group`) in provider `v0.14.0+`:

- `prisma-airs_supply_chain_group` with `HUGGING_FACE` and `S3` MODEL children (clean orphan-free lifecycle)
- `data.prisma-airs_supply_chain_group_rule_instances` (`artifact_type = "MODEL"`) + `prisma-airs_supply_chain_group_rule`
- `prisma-airs_supply_chain_model_security_group` (replaces deprecated `prisma-airs_supply_chain_security_group`)
- `data.prisma-airs_supply_chain_security_rules`, `data.prisma-airs_supply_chain_artifacts`, and `data.prisma-airs_supply_chain_artifact_scans` filtered to `MODEL` artifacts

## Migrating from Deprecated `prisma-airs_supply_chain_security_group`

Add a declarative `moved` block (Terraform 1.8+) to migrate existing state in place with zero remote changes:

```hcl
moved {
  from = prisma-airs_supply_chain_security_group.hugging_face
  to   = prisma-airs_supply_chain_model_security_group.hugging_face
}
```

> **Upstream lifecycle note:** Destroying a standalone `prisma-airs_supply_chain_model_security_group` (`/v1/security-groups`) deletes the MODEL child while leaving PANW's auto-created companion wrapper SCSG active. For new deployments, prefer `prisma-airs_supply_chain_group`.

## Usage

```bash
cp terraform.tfvars.example terraform.tfvars
terraform init
terraform validate
terraform plan -out=model-security.tfplan
terraform apply model-security.tfplan
```
