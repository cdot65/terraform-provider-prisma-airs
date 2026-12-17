# AI Gateway Example

Complete v0.14.0 AI Gateway control-plane configuration targeting an existing workspace UUID (`prisma-airs_workspace.<name>.id`):

- `prisma-airs_gateway_egress_allowlist`
- `prisma-airs_gateway_integration` (with custom `slug` and `tags`) + `prisma-airs_gateway_integration_workspace_binding`
- `prisma-airs_gateway_provider` (with custom `slug`)
- `prisma-airs_gateway_guardrail` + `prisma-airs_gateway_org_guardrail`
- `prisma-airs_gateway_config` (wiring `@<provider-slug>` + `input_guardrails` + model override)
- `prisma-airs_gateway_usage_limit` + `prisma-airs_gateway_rate_limit`
- `prisma-airs_gateway_service_api_key`
- Optional MCP chain (`mcp_integration` → `mcp_integration_workspace_binding` → `mcp_server`)
- Discovery: `data.prisma-airs_gateway_ai_providers`, `data.prisma-airs_gateway_configs`, `data.prisma-airs_gateway_egress_allowlists`

## Workspace Scoping Note

AI Gateway resources require the **Workspace Service UUID** (`prisma-airs_workspace.<name>.id`), not the IAM `scope_name`.

## Usage

```bash
export TF_VAR_upstream_api_key="your-provider-api-key"
cp terraform.tfvars.example terraform.tfvars
# Set workspace_id to an existing workspace UUID (from examples/platform or airs workspaces list)

terraform init
terraform validate
terraform plan -out=gateway.tfplan
terraform apply gateway.tfplan
```
