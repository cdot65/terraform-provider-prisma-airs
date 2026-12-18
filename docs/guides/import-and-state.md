---
page_title: "Import and state"
---

# Import and state

Import establishes Terraform ownership of existing AIRS infrastructure. Write the matching resource configuration first and use the identifier accepted by that resource.

| Resource | Import identifier |
| --- | --- |
| Parent workspace (`prisma-airs_workspace`) | `<workspace-uuid>`, `<workspace-uuid>/<scope-name>`, or `managed/<workspace-uuid>/<scope-name>` |
| Gateway workspace settings (`prisma-airs_gateway_workspace_settings`) | `<workspace-uuid>` (hydrates active `icon`, `defaults`, `rate_limits`, `usage_limits`) |
| SCM IAM access policy (`prisma-airs_iam_access_policy`) | Access-policy UUID |
| Workspace-scoped Gateway resources (`config`, `guardrail`, `provider`, `mcp_server`, `service_api_key`, `user_api_key`, `usage_limit`, `rate_limit`) | `<workspace-uuid>/<resource-id>` |
| Organisation Gateway resources (`egress_allowlist`, `integration`, `mcp_integration`, `org_guardrail`, `secret_reference`, `deployment`) | `<resource-id>` (or `<integration-uuid>/<workspace-uuid>` for workspace bindings) |
| Runtime security profile | `<scope-name>/<profile-name>` or bare `<profile-name>` (defaults to `workspace_default`; selects highest numeric revision) |
| Runtime custom topic | `<scope-name>/<topic-id>` or bare `<topic-id>` |
| Runtime API key | `<scope-name>/<api-key-id>` or bare `<api-key-id>` |
| Runtime customer app | `<scope-name>/<app-name>` or bare `<app-name>` |
| Red Team target | `<scope-name>/<uuid>`, `<scope-name>/<family>/<uuid>`, `<family>/<uuid>`, or bare `<uuid>` |
| Red Team custom prompt set | `<scope-name>/<uuid>` or bare `<uuid>` |
| Red Team adapter | `<scope-name>/<uuid>` or bare `<uuid>` (recovers script and complete variable inventory) |
| Unified Supply Chain group (`prisma-airs_supply_chain_group`) | Group UUID |
| Supply Chain group rule (`prisma-airs_supply_chain_group_rule`) | `<group-uuid>/<rule-instance-uuid>` |
| Standalone Model Security group (`prisma-airs_supply_chain_model_security_group`) | Group UUID |
| Supply Chain artifact override (`prisma-airs_supply_chain_artifact_override`) | Override UUID |

```bash
terraform import prisma-airs_workspace.applications '<workspace-uuid>/<scope-name>'
terraform import prisma-airs_gateway_workspace_settings.applications '<workspace-uuid>'
terraform import prisma-airs_runtime_security_profile.production 'workspace_default/production-profile'
terraform import prisma-airs_runtime_customer_app.chatbot 'workspace_default/customer-support-chatbot'
terraform import prisma-airs_red_team_target.app 'workspace_default/rest/00000000-0000-0000-0000-000000000000'
terraform plan
```

Use real identifiers from your tenant. Import supports active objects; archived workspaces, archived prompt sets, and tombstoned model/supply-chain groups are rejected.

## Versioned profile ownership

The security-profile resource owns all revisions under a name. Refresh follows the highest numeric revision regardless of active status, including changes made outside Terraform. Policy updates retain the resource address and create a new UUID/revision. Renaming transfers Terraform to the new name and leaves old history in AIRS.

**Destroy scope**
Destroy deletes every revision under the currently managed name, including revisions predating import. Confirm this ownership boundary before importing a shared profile.


## Secrets and unavailable values

An imported API key has a null key secret because the one-time secret cannot be retrieved. Imported targets recover usable observable payloads, request headers, OAuth injection templates, and fixed settings. Unavailable credentials and masked inputs remain null: matching configuration permits read/refresh and no-op plans, while writes require complete inputs. `unavailable_fields` records explicit redactions that must be restored before updating. Omitted native response keys remain null until supplied.

[Adapter import](https://cdot65.github.io/terraform-provider-prisma-airs/resources/red-team-adapter/) recovers scripts, channels, and the complete variable key/type inventory. Keep every SECRET key with a null value to retain its stored value during an adapter update. Omitted keys are deleted. Imported ACTIVE adapters record execution enabled; subsequent writes with that setting execute the script. Import itself never executes it.

Native Gateway routing objects support bare HCL nulls after import. Existing state created by older releases may retain typed nulls; back up state and reimport affected routing configurations to normalize their types without API writes, then verify an ordinary plan.

`api_key`, `auth_code`, deployment-profile `profile_id` and `details`, and target authentication values are sensitive. Sensitivity hides ordinary terminal output but retains secrets in Terraform state and saved plans. Use an access-controlled backend and sensitive output declarations.

## Service deletion behavior

| Object | Result |
| --- | --- |
| Parent workspace (`prisma-airs_workspace`) | Non-deletable (`HTTP 405`); cleans owned managed IAM scope, removes state, and emits a retention warning |
| Gateway workspace settings (`prisma-airs_gateway_workspace_settings`) | Clears only managed `icon`, `defaults`, `rate_limits`, and `usage_limits`; leaves workspace active and untouched |
| Named security profile | Deletes all revisions of the managed name |
| API key | Deletes key; the service can cascade deletion to its customer app |
| Supply Chain / Model Security group | Leaves a tombstone; Terraform treats it as absent |
| Supply Chain group rule | Restores the captured `original_state` baseline rather than deleting the rule definition |
| Custom prompt set | Archives the set; Terraform treats it as absent |
| Network Broker channel | Externally managed; target operations leave it untouched |

If an imported customer app disappears, refresh removes it from state. The next plan proposes creation, which the import-only resource cannot perform. Restore or establish the app externally and import it again.
