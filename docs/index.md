---
page_title: "Prisma AIRS Provider"
---

# Prisma AIRS Terraform Provider

Terraform provider for Palo Alto Networks **Prisma AIRS** — manage AI security infrastructure as code across all five AIRS product domains.

## Products

The [product catalog](https://cdot65.github.io/terraform-provider-prisma-airs/reference/) derives available resources and data sources from the provider registrations:

- **Platform & Workspaces:** parent AIRS workspaces (`prisma-airs_workspace` with `moved {}` migration from legacy Gateway workspaces), SCM IAM access policies (`prisma-airs_iam_access_policy`), and workspace/policy discovery.
- **AI Runtime Security:** workspace-scoped directional and classic security profiles, custom topics, API keys, customer apps, DLP profiles, and deployment profiles.
- **AI Red Teaming:** workspace-scoped targets, Python adapters, custom prompt sets, and adapter discovery.
- **AI Gateway:** workspace settings (`prisma-airs_gateway_workspace_settings` for `defaults.metadata`, `icon`, and workspace limits), egress allowlists, routing configs, guardrails, tagged custom-slug integrations and providers, workspace bindings, MCP servers, keys, limits, secret references, deployments, and metadata discovery.
- **AI Supply Chain Security:** unified Supply Chain Security Groups and rule instances, delineated Model Security groups (`moved {}` migration), GA Agent/Skill artifact overrides and telemetry discovery, rule catalog filtering, and legacy Skill Scanning preview.

## Key Features

- **Full AIRS management coverage** — 35 resources and 39 data sources across five domains
- **Built on prisma-airs-go** — uses published Go SDK v0.10.0 with strict drift decoding
- **Terraform Plugin Framework** — modern provider architecture with typed native HCL schemas
- **OAuth2 authentication** — single shared client credentials grant across all AIRS APIs
- **Environment variable fallback** — provider config or env vars for credentials and endpoints

## Architecture

Terraform → provider → prisma-airs-go SDK → AIRS service APIs. See the [architecture guide](https://cdot65.github.io/terraform-provider-prisma-airs/development/architecture/) for the product modules.

These guides describe provider v0.14.1, built on published Go SDK v0.10.0. See [Getting started](https://cdot65.github.io/terraform-provider-prisma-airs/getting-started/) and [Migration](https://cdot65.github.io/terraform-provider-prisma-airs/guides/migration/) for installation, workspace scoping, and zero-downtime `moved {}` state upgrades.

## Quick Links

- [Installation](https://cdot65.github.io/terraform-provider-prisma-airs/getting-started/installation/)
- [Quick Start](https://cdot65.github.io/terraform-provider-prisma-airs/getting-started/quick-start/)
- [Configuration](https://cdot65.github.io/terraform-provider-prisma-airs/getting-started/configuration/)
- [Provider Configuration Reference](https://cdot65.github.io/terraform-provider-prisma-airs/reference/provider-configuration/)

## Example Usage

```hcl
# Setup: Declare the provider required by this configuration.
terraform {
  required_providers {
    prisma-airs = {
      source  = "cdot65/prisma-airs"
      version = "~> 0.14.1"
    }
  }
}

# Authentication: Use the selected tenant credentials for this provider configuration.
provider "prisma-airs" {}
```

Configure `PANW_MGMT_CLIENT_ID`, `PANW_MGMT_CLIENT_SECRET`, and `PANW_MGMT_TSG_ID` through your secret manager. See the [provider schema](https://cdot65.github.io/terraform-provider-prisma-airs/reference/generated/provider/) for every argument.

## Product endpoint configuration

OAuth credentials (`client_id`, sensitive `client_secret`, and `tsg_id`), `token_endpoint`, and parent Platform endpoints (`workspace_service_endpoint`, `iam_endpoint`) are shared at the top level. Product-specific endpoint overrides live in optional product blocks; omit them for environment/SDK defaults.

```hcl
# Authentication: Use the selected tenant credentials and optional endpoint overrides.
provider "prisma-airs" {
  workspace_service_endpoint = "https://api.sase.paloaltonetworks.com/airs/workspace/v1"
  iam_endpoint               = "https://api.apps.paloaltonetworks.com/iam/v1"

  runtime {
    mgmt_endpoint = "https://api.sase.paloaltonetworks.com/aisec"
  }

  red_team {
    data_endpoint = "https://api.sase.paloaltonetworks.com/ai-red-teaming/data-plane"
    mgmt_endpoint = "https://api.sase.paloaltonetworks.com/ai-red-teaming/mgmt-plane"
  }

  gateway {
    data_endpoint  = "https://api.apps.paloaltonetworks.com/ai_gw/v2"
    admin_endpoint = "https://api.apps.paloaltonetworks.com/ai_gw/admin/v2"
  }

  supply_chain {
    data_endpoint = "https://api.sase.paloaltonetworks.com/aims/data"
    mgmt_endpoint = "https://api.sase.paloaltonetworks.com/aims/mgmt"
  }
}
```

See the [Gateway workflow](https://cdot65.github.io/terraform-provider-prisma-airs/guides/gateway-workflow/), [product configuration](https://cdot65.github.io/terraform-provider-prisma-airs/reference/provider-configuration/) for environment mappings, and [migration](https://cdot65.github.io/terraform-provider-prisma-airs/guides/migration/) before upgrading existing state.
