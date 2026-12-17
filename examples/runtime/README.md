# AI Runtime Security Example

Focused configuration for workspace-scoped AI Runtime Security in provider `v0.14.0+`:

- `prisma-airs_runtime_custom_topic`
- `prisma-airs_runtime_security_profile` (directional `per_content_type` profile + optional classic DLP-bound profile)
- `prisma-airs_runtime_api_key` (optional, when `deployment_auth_code` is provided)
- `data.prisma-airs_runtime_dlp_profiles` and `data.prisma-airs_runtime_deployment_profiles`

## Workspace Scoping Note

AI Runtime Security requires the workspace's **SCM IAM `scope_name`** (`prisma-airs_workspace.<name>.scope_name` or `"workspace_default"`) in `workspace_id` — do **not** pass a Workspace Service UUID.

## Usage

```bash
cp terraform.tfvars.example terraform.tfvars
terraform init
terraform validate
terraform plan -out=runtime.tfplan
terraform apply runtime.tfplan
```
