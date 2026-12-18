# Complete Prisma AIRS Example (All Active Resources)

This root module configures **all 33 active (non-deprecated) resources** across every Prisma AIRS product domain in provider `v0.14.1+`, split by domain for readability:

| File | Product Domain | Resources Configured |
| --- | --- | --- |
| [`platform.tf`](platform.tf) | Platform & Workspaces | `prisma-airs_workspace`, `prisma-airs_iam_access_policy` |
| [`runtime.tf`](runtime.tf) | AI Runtime Security | `prisma-airs_runtime_custom_topic`, `prisma-airs_runtime_security_profile` (directional), `prisma-airs_runtime_api_key`*, `prisma-airs_runtime_customer_app`* |
| [`red_team.tf`](red_team.tf) | AI Red Teaming | `prisma-airs_red_team_custom_prompt_set`, `prisma-airs_red_team_target` (REST + optional adapter-backed), `prisma-airs_red_team_adapter` |
| [`gateway.tf`](gateway.tf) | AI Gateway | `prisma-airs_gateway_workspace_settings`, `prisma-airs_gateway_egress_allowlist`, `prisma-airs_gateway_integration`, `prisma-airs_gateway_integration_workspace_binding`, `prisma-airs_gateway_provider`, `prisma-airs_gateway_guardrail`, `prisma-airs_gateway_org_guardrail`, `prisma-airs_gateway_config`, `prisma-airs_gateway_mcp_integration`, `prisma-airs_gateway_mcp_integration_workspace_binding`, `prisma-airs_gateway_mcp_server`, `prisma-airs_gateway_usage_limit`, `prisma-airs_gateway_rate_limit`, `prisma-airs_gateway_service_api_key`, `prisma-airs_gateway_user_api_key`*, `prisma-airs_gateway_secret_reference`*, `prisma-airs_gateway_deployment`* |
| [`supply_chain.tf`](supply_chain.tf) | AI Supply Chain Security | `prisma-airs_supply_chain_group`, `prisma-airs_supply_chain_group_rule`, `prisma-airs_supply_chain_model_security_group`, `prisma-airs_supply_chain_artifact_override`, plus opt-in legacy `prisma-airs_supply_chain_skill_scanning_{instance,rule,override}`* |

\* Resources marked with `*` are gated behind boolean variables (default `false`) because they require tenant-specific prerequisites (such as a deployment auth code, imported app, user UUID, external secret manager, Network Broker channel, or legacy AgentGuard preview endpoints).

> **Deprecated resources (2 of 35):** `prisma-airs_gateway_workspace` (replaced by `prisma-airs_workspace` + `prisma-airs_gateway_workspace_settings`) and `prisma-airs_supply_chain_security_group` (replaced by `prisma-airs_supply_chain_model_security_group`) are intentionally omitted here; see [`../platform/`](../platform/), [`../gateway-workspaces/`](../gateway-workspaces/), and [`../model-security/`](../model-security/) for declarative `moved {}` migration examples.

## Workspace Identifier Cheat Sheet

| Product Plane | Expected `workspace_id` | Example Reference |
| --- | --- | --- |
| AI Gateway | Workspace Service UUID | `prisma-airs_workspace.main.id` |
| AI Runtime Security | SCM IAM `scope_name` | `prisma-airs_workspace.main.scope_name` or `"workspace_default"` |
| AI Red Teaming | SCM IAM `scope_name` | `prisma-airs_workspace.main.scope_name` or `"workspace_default"` |

## Usage

```bash
export PANW_MGMT_CLIENT_ID="your-client-id"
export PANW_MGMT_CLIENT_SECRET="your-client-secret"
export PANW_MGMT_TSG_ID="your-tsg-id"
export TF_VAR_upstream_ai_api_key="your-openai-key"
export TF_VAR_red_team_target_api_key="your-app-key"

cp terraform.tfvars.example terraform.tfvars
# Edit terraform.tfvars with your principal and prefix

terraform init
terraform validate
terraform plan -out=complete.tfplan
terraform apply complete.tfplan
```

## Cleanup

```bash
terraform plan -destroy -out=destroy.tfplan
terraform apply destroy.tfplan
```

> **Note:** Because the AIRS Workspace Service does not support workspace deletion (`HTTP 405`), destroying `prisma-airs_workspace.main` cleans up its owned IAM scope, removes it from Terraform state, and logs a warning with the retained workspace UUID. Similarly, destroying `prisma-airs_supply_chain_model_security_group.standalone_models` leaves PANW's auto-created companion wrapper SCSG active; prefer `prisma-airs_supply_chain_group` for orphan-free lifecycle management.
