# terraform-provider-prisma-airs

[![CI](https://github.com/cdot65/terraform-provider-prisma-airs/actions/workflows/ci.yml/badge.svg)](https://github.com/cdot65/terraform-provider-prisma-airs/actions/workflows/ci.yml)
[![Tests](https://github.com/cdot65/terraform-provider-prisma-airs/actions/workflows/test.yml/badge.svg)](https://github.com/cdot65/terraform-provider-prisma-airs/actions/workflows/test.yml)
[![Go 1.25.6+](https://img.shields.io/badge/go-%3E%3D1.25.6-00ADD8)](https://go.dev/)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](https://opensource.org/licenses/MIT)

Terraform provider for Palo Alto Networks **Prisma AIRS** — manage AI security infrastructure as code, organized by product.

Built on the [prisma-airs-go](https://github.com/cdot65/prisma-airs-go) SDK using the [Terraform Plugin Framework](https://developer.hashicorp.com/terraform/plugin/framework).

The provider uses published Go SDK v0.10.0 for parent-level AIRS workspaces and SCM IAM access policies, cross-product workspace scoping, directional Runtime security profiles, AI Gateway management (including egress allowlists, tags, and custom slugs), and unified Supply Chain Security Groups and GA Agent/Skill artifact security — with zero-downtime `moved {}` migration for existing state. Review the [migration guide](https://cdot65.github.io/terraform-provider-prisma-airs/guides/migration/) before upgrading existing configurations and state.

## Quick Start

```hcl
terraform {
  required_providers {
    prisma-airs = {
      source  = "cdot65/prisma-airs"
      version = "~> 0.14.0"
    }
  }
}

provider "prisma-airs" {}
```

```bash
export PANW_MGMT_CLIENT_ID="your-client-id"
export PANW_MGMT_CLIENT_SECRET="your-client-secret"
export PANW_MGMT_TSG_ID="1234567890"
terraform init && terraform apply
```

## Coverage

35 resources and 39 data sources across five domains:

| Product | Current functionality |
| --- | --- |
| Platform & Workspaces | Parent workspaces (`prisma-airs_workspace` with `moved {}` from Gateway workspaces), SCM IAM access policies, and workspace/policy discovery (2 resources, 3 data sources) |
| AI Runtime Security | Workspace-scoped directional profiles, topics, API keys, customer apps, DLP and deployment catalogs (4 resources, 2 data sources) |
| AI Red Teaming | Workspace-scoped targets, adapters, custom prompt sets, and adapter discovery (3 resources, 2 data sources) |
| AI Gateway | 18 management resources and 17 discovery data sources including workspace settings (`defaults.metadata`, `icon`, workspace limits), egress allowlists, clearable tags, custom slugs, and workspace-scoped routing |
| AI Supply Chain Security | Unified Supply Chain Security Groups & rule instances, delineated Model Security groups (`moved {}` migration), GA artifact overrides/artifacts/scans, rule catalog filtering, and legacy Skill Scanning preview (8 resources, 15 data sources) |

See the [generated product catalog](https://cdot65.github.io/terraform-provider-prisma-airs/reference/) for exact Terraform names. Parent endpoint overrides (`workspace_service_endpoint`, `iam_endpoint`) live at the provider root; product overrides use optional `runtime`, `red_team`, `gateway`, and `supply_chain` blocks; credentials remain shared.

## Documentation

Full docs: **[cdot65.github.io/terraform-provider-prisma-airs](https://cdot65.github.io/terraform-provider-prisma-airs/)**

## Development

Install Go 1.25.6+ and Terraform 1.11+ (CI uses Terraform 1.16.4). Put Terraform on `PATH`, or point `TF_ACC_TERRAFORM_PATH` at an installed binary. Mock Terraform lifecycle tests require the CLI but no API credentials. CI uses golangci-lint v2.14.0.

```bash
make build          # build provider binary
make check          # fmt + vet + lint + test
make testacc        # acceptance tests (requires credentials)
make docs-serve     # serve Docusaurus locally
```

Documentation tooling requires Node 24+. Run `npm ci --prefix docs-site` once, then `make docs-serve`, `make docs-build`, or `make docs-check`.

## License

[MIT](LICENSE)
