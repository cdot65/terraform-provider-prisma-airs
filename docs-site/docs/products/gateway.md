# AI Gateway

AI Gateway management in provider **v0.14.1** covers 18 Gateway resources (17 active plus deprecated `prisma-airs_gateway_workspace`) and 17 discovery data sources (15 active plus 2 deprecated), including native HCL routing documents, workspace-specific Gateway settings (`prisma-airs_gateway_workspace_settings`), egress allowlists, clearable tags, caller-chosen immutable slugs, explicit workspace bindings, and verified deletion/archival.

Start with [parent workspaces](../resources/workspace.md) and [Gateway workspace settings](../resources/gateway-workspace-settings.md) for workspace provisioning, `defaults.metadata`, `icon`, and workspace-level limits, or use the [Gateway workflow](../guides/gateway-workflow.md), [complete Gateway example](../examples/gateway.md), and [generated product inventory](../reference/index.md). Shared OAuth credentials and an existing or Terraform-managed AIRS workspace UUID (`prisma-airs_workspace.<name>.id`) are required. See [provider settings](../reference/provider-configuration.md) for the `gateway` endpoint block.

## Discover upstream providers

Use the [AI provider catalog data source](../data-sources/gateway-ai-providers.md) to resolve upstream provider-family UUIDs by exact catalog slug (`open-ai` for OpenAI, `anthropic` for Anthropic) instead of copying raw UUIDs. See the [OpenAI GPT and Claude Opus example](../examples/gateway.md).
