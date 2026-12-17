# AI Red Teaming Example

Focused configuration for workspace-scoped AI Red Teaming in provider `v0.14.0+`:

- `prisma-airs_red_team_custom_prompt_set`
- `prisma-airs_red_team_target` (native `rest {}`, optional `openai {}`, optional `adapter {}`)
- `prisma-airs_red_team_adapter` (draft Python adapter with `VAR` and `SECRET` variables)
- `data.prisma-airs_red_team_adapters` and `data.prisma-airs_red_team_adapter`

## Workspace Scoping Note

AI Red Teaming strictly requires the workspace's **SCM IAM `scope_name`** (`prisma-airs_workspace.<name>.scope_name` or `"workspace_default"`) in `workspace_id`. Passing a Workspace Service UUID returns `HTTP 404 (resource_not_found)`.

## Usage

```bash
export TF_VAR_rest_api_key="your-target-api-key"
cp terraform.tfvars.example terraform.tfvars
terraform init
terraform validate
terraform plan -out=red-team.tfplan
terraform apply red-team.tfplan
```
