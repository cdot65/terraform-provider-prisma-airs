# Environment variables

The provider reads these environment variables when their corresponding attributes are unset. It resolves one common OAuth identity and passes it to all service clients.

| Variable | Provider attribute | Purpose |
| --- | --- | --- |
| `PANW_MGMT_CLIENT_ID` | `client_id` | OAuth client ID |
| `PANW_MGMT_CLIENT_SECRET` | `client_secret` | OAuth client secret; sensitive |
| `PANW_MGMT_TSG_ID` | `tsg_id` | Tenant service group ID |
| `PANW_MGMT_TOKEN_ENDPOINT` | `token_endpoint` | Common OAuth token endpoint override |
| `PANW_WORKSPACE_SERVICE_ENDPOINT` | `workspace_service_endpoint` | Parent AIRS Workspace Service endpoint override |
| `PANW_IAM_ENDPOINT` | `iam_endpoint` *(or deprecated `gateway.iam_endpoint`)* | SCM IAM endpoint override for workspace scopes and access policies |
| `PANW_MGMT_ENDPOINT` | `runtime.mgmt_endpoint` | AI Runtime Security management API override |
| `PANW_RED_TEAM_DATA_ENDPOINT` | `red_team.data_endpoint` | AI Red Teaming data API override |
| `PANW_RED_TEAM_MGMT_ENDPOINT` | `red_team.mgmt_endpoint` | AI Red Teaming management API override |
| `PANW_AI_GW_DATA_ENDPOINT` | `gateway.data_endpoint` | AI Gateway data-plane management override |
| `PANW_AI_GW_ADMIN_ENDPOINT` | `gateway.admin_endpoint` | AI Gateway admin-plane management override |
| `PANW_MODEL_SEC_DATA_ENDPOINT` | `supply_chain.data_endpoint` | Supply Chain Security data API override (models, artifacts, scans) |
| `PANW_MODEL_SEC_MGMT_ENDPOINT` | `supply_chain.mgmt_endpoint` | Supply Chain Security management API override (groups, rules, overrides) |

An explicit provider attribute takes precedence over its corresponding variable. Service-specific SDK credential prefixes do not establish separate identities through this provider. Use [aliased configurations](../getting-started/configuration.md#separate-tenants) for distinct credentials.

## Local development

`TF_CLI_CONFIG_FILE` selects your Terraform CLI configuration, including a development override. See [Installation](../getting-started/installation.md).

Terraform does not load `.env` automatically. Repository examples may use `../../scripts/terraform-env.sh plan` to load a local file; CI should use its secret-store integration. Keep credentials and state out of source control.

## Skill Scanning (legacy AgentGuard preview)

`PANW_SKILL_SCANNING_DATA_ENDPOINT` and `PANW_SKILL_SCANNING_MGMT_ENDPOINT` configure the two bases under `supply_chain`. Both are required for `prisma-airs_supply_chain_skill_scanning_*` resources and data sources. Explicit `skill_scanning_data_endpoint` / `skill_scanning_mgmt_endpoint` settings take precedence. Established `PANW_AGENT_GUARD_*_ENDPOINT` SDK variables remain fallback aliases; shared `PANW_MGMT_*` credentials are used.
