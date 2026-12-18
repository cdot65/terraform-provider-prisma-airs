---
page_title: "AI Gateway workflow"
---

# AI Gateway workflow

Provider v0.14.1 includes 18 Gateway resources (17 active plus deprecated `prisma-airs_gateway_workspace`) and 17 discovery data sources (15 active plus 2 deprecated), covering Gateway workspace settings (`prisma-airs_gateway_workspace_settings`), egress allowlists, routing configs, guardrails, tagged custom-slug integrations and providers, explicit workspace bindings, MCP servers, service/user API keys, usage/rate limits, secret references, deployments, and provider-family catalog discovery. See the [derived product catalog](https://cdot65.github.io/terraform-provider-prisma-airs/reference/) for exact names and schemas.

## Configure access

Use the shared SCM OAuth credentials and TSG defaults. Configure parent Platform endpoints (`workspace_service_endpoint`, `iam_endpoint`) at the top level and optional Gateway overrides (`data_endpoint`, `admin_endpoint`) inside the `gateway` block; otherwise `PANW_WORKSPACE_SERVICE_ENDPOINT`, `PANW_IAM_ENDPOINT`, `PANW_AI_GW_DATA_ENDPOINT`, `PANW_AI_GW_ADMIN_ENDPOINT`, and SDK defaults apply.

Create workspaces with [`prisma-airs_workspace`](https://cdot65.github.io/terraform-provider-prisma-airs/resources/workspace/) and attach Gateway-specific defaults (`defaults.metadata`, `defaults.config_id`), `icon`, or workspace-level `rate_limits` / `usage_limits` with [`prisma-airs_gateway_workspace_settings`](https://cdot65.github.io/terraform-provider-prisma-airs/resources/gateway-workspace-settings/). Grant workspace access explicitly with [`prisma-airs_iam_access_policy`](https://cdot65.github.io/terraform-provider-prisma-airs/resources/iam-access-policy/).

## Establish dependencies

Create an organization integration (with optional `tags` and caller-chosen immutable `slug`), then its workspace-binding resource (`workspace_id = prisma-airs_workspace.<name>.id`), then a workspace provider or MCP server. Declare `depends_on` on the binding. Bindings manage only their own integration/workspace pair; they never replace every workspace mapping or create default providers. Import existing enabled pairs before managing them. If workspace-list metadata reports truncation and the pair is not visible, Terraform returns a verification error and retains state rather than declaring the binding absent.

See the [complete Gateway example](https://cdot65.github.io/terraform-provider-prisma-airs/examples/gateway/) or [repository Gateway root](https://github.com/cdot65/terraform-provider-prisma-airs/tree/main/examples/gateway). Use `data.prisma-airs_workspaces` or `airs workspaces list` to locate existing workspace UUIDs. Resolve upstream provider-family IDs with the [AI provider catalog data source](https://cdot65.github.io/terraform-provider-prisma-airs/data-sources/gateway-ai-providers/), using `open-ai` for OpenAI and `anthropic` for Anthropic.

## Review routing changes

Write complete native HCL routing objects. Config updates retain the resource ID and change `version_id`; unchanged fields stay visible and known in the plan. The API replaces the whole document, so include settings you intend to retain. Remote document changes are refreshed as drift. Reference existing provider/integration or secret-reference identifiers rather than embedding plaintext credentials. JSON-string inputs and recognized credential fields are rejected.

## Preserve secrets

Guardrail parameter maps, integration/MCP configuration, manager auth, and deployment inputs are sensitive desired settings; masked reads cannot detect arbitrary drift inside those values. Removing a sensitive input does not erase remote credentials. Supply an explicit new value or deliberately replace the object. API keys and deployment creation outputs are one-time material: preserve them in a secret store, protect state, and never expect import to recover them. Key or deployment auth rotation is not automatic.

## Recover a failed follow-up read

A successful create saves the resource ID and available one-time outputs before its detail read. If that read fails, Terraform may mark the object tainted. Verify the object remotely first. If it is correct, run `terraform untaint <resource-address>` before applying again; otherwise a replacement can delete an API key or archive a deployment and issue new credentials. Fix noncanonical configuration values reported by reconciliation errors before retrying. The recovery checkpoint prioritizes identity and one-time outputs; a plan after untaint may re-send configured optional values that the create receipt did not echo. Review that plan before applying. A successful update followed by a failed read is already applied remotely; its computed fields reconcile on the next refresh.

## Discover metadata

Data sources return a page of safe metadata. Config and deployment routes expose no paging in the current SDK. An incomplete-list warning appears when their reported total exceeds the returned records; never use a page to prove absence. Other list sources accept one-based HCL pages, mapped to the API's zero-based index.

## Destroy owned objects

Providers and servers depend on their workspace bindings and are removed first. Binding destruction disables only the owned pair. Destroying `prisma-airs_gateway_workspace_settings` clears only the settings it managed without archiving the parent workspace or modifying IAM scopes. Deployment destruction archives the registration and verifies its status; discovery may still list archived records. Other resources verify remote absence. Externally archived/deleted child objects leave managed state on refresh.

The provider does not perform inference, MCP tool invocation, scans, connectivity probes, connection termination, usage-counter resets, infrastructure provisioning, integration model selection, MCP capabilities/access synchronization, or guardrail MCP mapping synchronization. Those lifecycle/configuration extensions need their own ownership designs and tests.
