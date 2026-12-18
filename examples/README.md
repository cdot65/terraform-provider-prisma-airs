# Prisma AIRS Terraform Examples

Working, validated Terraform configurations for `terraform-provider-prisma-airs` `v0.14.0+`.

## Complete Configuration

| Directory | Description |
| --- | --- |
| [`complete/`](complete/) | All **33 active resources** across Platform & Workspaces, AI Runtime Security, AI Red Teaming, AI Gateway, and AI Supply Chain Security in one modular root |

## Focused Domain Examples

| Directory | Domain | What It Demonstrates |
| --- | --- | --- |
| [`platform/`](platform/) | Platform & Workspaces | Parent `prisma-airs_workspace` (`managed` and `external`), `prisma-airs_iam_access_policy` (scope + PRN), workspace & policy discovery, and `moved {}` migration |
| [`gateway/`](gateway/) | AI Gateway | Workspace settings (`defaults.metadata`, `icon`), egress allowlist, tagged integration with custom slug, workspace binding, custom-slug provider, workspace & org guardrails, routing config, usage/rate limits, service API key, and optional MCP chain |
| [`runtime/`](runtime/) | AI Runtime Security | Workspace-scoped custom topics, directional (`per_content_type`) and classic DLP-bound security profiles, optional Runtime API key, and DLP/deployment profile discovery |
| [`red-team/`](red-team/) | AI Red Teaming | Workspace-scoped custom prompt sets, native REST and optional OpenAI targets, draft Python adapter (`adapter.py`), optional adapter-backed target, and adapter discovery |
| [`agent-security/`](agent-security/) | AI Supply Chain (Agents & Skills) | Unified `prisma-airs_supply_chain_group` (`skill_security_group {}`), HCL-native `data.prisma-airs_supply_chain_group_rule_instances`, `prisma-airs_supply_chain_group_rule`, `prisma-airs_supply_chain_artifact_override`, and SKILL inventory/scan discovery |
| [`model-security/`](model-security/) | AI Supply Chain (ML Models) | Unified `prisma-airs_supply_chain_group` (`HUGGING_FACE` + `S3`), `prisma-airs_supply_chain_model_security_group` (with `moved {}` migration guide), MODEL rule enforcement, and filtered catalog rule discovery |

## Additional Scenario Configurations

| Directory | Scenario |
| --- | --- |
| [`directional-security-profile/`](directional-security-profile/) | Full 4-direction (`prompt`, `response`, `tool_call`, `tool_response`) Runtime Security profile with DLP and database rules |
| [`security-profiles/`](security-profiles/) | Multi-profile classic AI Runtime Security suite |
| [`ai-red-teaming/`](ai-red-teaming/) | Multi-endpoint REST + AWS Bedrock Red Teaming target suite |
| [`gateway-workspaces/`](gateway-workspaces/) | Legacy deprecated `prisma-airs_gateway_workspace` reference (migrate to [`platform/`](platform/) via `moved {}`) |

## Workspace Identifier Quick Reference

| Product Domain | Expected `workspace_id` | Example |
| --- | --- | --- |
| **AI Gateway** (`prisma-airs_gateway_*`) | Workspace Service UUID | `prisma-airs_workspace.<name>.id` |
| **AI Runtime Security** (`prisma-airs_runtime_*`) | SCM IAM `scope_name` | `prisma-airs_workspace.<name>.scope_name` or `"workspace_default"` |
| **AI Red Teaming** (`prisma-airs_red_team_*`) | SCM IAM `scope_name` | `prisma-airs_workspace.<name>.scope_name` or `"workspace_default"` |

## Validating Locally

Every folder under `examples/` is formatted with `terraform fmt` and validated offline against the built provider binary:

```bash
make build
terraform fmt -check -recursive examples/
```
