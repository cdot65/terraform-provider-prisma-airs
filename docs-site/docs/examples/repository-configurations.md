# Repository configurations

## Provider-checkout example roots (v0.14.0)

Every configuration in the provider repository's [`examples/`](https://github.com/cdot65/terraform-provider-prisma-airs/tree/main/examples) directory is formatted with `terraform fmt` and validated against the provider `v0.14.0` schema.

### Complete reference and domain-focused roots

| Directory | Domain | Purpose |
| --- | --- | --- |
| `examples/complete/` | All 5 domains | Configures all **33 active resources** (plus representative discovery data sources) in one modular root |
| `examples/platform/` | Platform & Workspaces | Managed and external `prisma-airs_workspace`, `prisma-airs_iam_access_policy` (scope and explicit PRN), and `moved {}` migration |
| `examples/gateway/` | AI Gateway | Workspace settings (`defaults.metadata`, `icon`), egress allowlist, tagged custom-slug integration, workspace binding, custom-slug provider, workspace and org guardrails, routing config, usage/rate limits, service API key, and optional MCP chain |
| `examples/runtime/` | AI Runtime Security | Workspace-scoped (`scope_name`) custom topics, directional (`per_content_type`) and classic DLP-bound security profiles, optional Runtime API key, and DLP/deployment profile discovery |
| `examples/red-team/` | AI Red Teaming | Workspace-scoped (`scope_name`) custom prompt sets, native REST and optional OpenAI targets, draft Python adapter (`adapter.py`), optional adapter-backed target, and adapter discovery |
| `examples/agent-security/` | AI Supply Chain (Agents & Skills) | Unified `prisma-airs_supply_chain_group` (`skill_security_group {}`), HCL-native `data.prisma-airs_supply_chain_group_rule_instances`, `prisma-airs_supply_chain_group_rule`, `prisma-airs_supply_chain_artifact_override`, and SKILL telemetry discovery |
| `examples/model-security/` | AI Supply Chain (ML Models) | Unified `prisma-airs_supply_chain_group` (`HUGGING_FACE` + `S3`), standalone `prisma-airs_supply_chain_model_security_group` (with `moved {}` guide), MODEL rule enforcement, and filtered catalog/scan discovery |

### Additional retained scenarios

| Directory | Purpose |
| --- | --- |
| `examples/directional-security-profile/` | Full four-direction (`prompt`, `response`, `tool_call`, `tool_response`) Runtime Security profile with DLP and database rules |
| `examples/security-profiles/` | Multiple classic Runtime Security profiles with varied policy controls |
| `examples/ai-red-teaming/` | Multi-endpoint REST and AWS Bedrock Red Team targets plus prompt sets |
| `examples/gateway-workspaces/` | Deprecated `prisma-airs_gateway_workspace` reference (prefer `examples/platform/` and migrate via `moved {}`) |

## Quick start from a provider checkout

```bash
git clone https://github.com/cdot65/terraform-provider-prisma-airs.git
cd terraform-provider-prisma-airs/examples/runtime
cp terraform.tfvars.example terraform.tfvars
# Load PANW_MGMT_CLIENT_ID, PANW_MGMT_CLIENT_SECRET, and PANW_MGMT_TSG_ID from your secret store
terraform init
terraform validate
terraform plan -out=create.tfplan
terraform apply create.tfplan
```

Remember the product-plane workspace identifier convention verified in [v0.14.0 live verification](../development/v0-14-0-live-verification.md):
- Pass `prisma-airs_workspace.<name>.id` (Workspace Service UUID) to **AI Gateway** resources.
- Pass `prisma-airs_workspace.<name>.scope_name` (or `"workspace_default"`) to **AI Runtime Security** and **AI Red Teaming** resources.

## Standalone product projects

The [Prisma AIRS Terraform examples repository](https://github.com/cdot65/prisma-airs-terraform-examples) also provides independent product-specific repositories with getting-started walkthroughs and application connectivity helpers.

Supply `PANW_MGMT_*` credentials and sensitive `TF_VAR_*` inputs through the environment or your secret manager. `terraform.tfvars.example` files hold nonsecret defaults only. Network Broker targets require an existing channel managed outside Terraform.

The provider's Go unit tests, docs validation harness, and [v0.14.0 live verification record](../development/v0-14-0-live-verification.md) verify schema, import, `moved {}`, and CRUD behavior end to end.
