# Agent & Skill Supply Chain Security Example

Focused configuration for GA Agent & Skill Supply Chain Security in provider `v0.14.0+`:

- `prisma-airs_supply_chain_group` with `skill_security_group {}`
- `data.prisma-airs_supply_chain_group_rule_instances` (`artifact_type = "SKILL"`) to discover `rule_instance_uuid` directly in HCL
- `prisma-airs_supply_chain_group_rule` to enforce `BLOCKING` and safely restore `original_state` on destroy
- `prisma-airs_supply_chain_artifact_override` (`artifact_type = "SKILL"`) for SHA-256 fingerprint allowlisting
- Read-only discovery: `data.prisma-airs_supply_chain_security_rules`, `data.prisma-airs_supply_chain_artifacts`, `data.prisma-airs_supply_chain_artifact_scans`, `data.prisma-airs_supply_chain_artifact_overrides`

> **GA vs Legacy AgentGuard Preview:** New deployments should use these GA `prisma-airs_supply_chain_*` resources (no extra `PANW_SKILL_SCANNING_*` endpoints required). Tenants still running the legacy AgentGuard preview can reference `examples/complete/supply_chain.tf` (`enable_legacy_skill_scanning = true`).

## Usage

```bash
cp terraform.tfvars.example terraform.tfvars
terraform init
terraform validate
terraform plan -out=agent-security.tfplan
terraform apply agent-security.tfplan
```
