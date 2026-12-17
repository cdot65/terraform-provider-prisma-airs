# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Overview

Terraform provider for Palo Alto Networks Prisma AIRS. Built on the [prisma-airs-go](https://github.com/cdot65/prisma-airs-go) SDK (v0.10.0). Organized around five product modules: Platform & Workspaces (`TopLevel: true`), AI Runtime Security, AI Red Teaming, AI Gateway, and AI Supply Chain Security (34 resources, 38 data sources).

## Commands

Before `make test` or `make check`, install Terraform 1.11+ on `PATH` or set `TF_ACC_TERRAFORM_PATH` to its binary. Mock lifecycle tests run without API credentials; CI installs Terraform 1.16.4 explicitly.

```bash
make fmt            # gofmt -s -w .
make vet            # go vet ./...
make lint           # golangci-lint run ./...
make test           # go test -race ./...
make test-coverage  # go test -race -coverprofile=coverage.out ./...
make testacc        # TF_ACC=1 acceptance tests (requires real credentials)
make build          # go build -o terraform-provider-prisma-airs
make check          # fmt + vet + lint + test (CI equivalent)
make install        # install provider locally for terraform development
make generate       # build provider + generate exact Docusaurus schema pages
make docs-serve     # Docusaurus development server
```

Run a single test:

```bash
go test -v ./internal/provider/ -run TestSecurityProfileResource
go test -v ./... -run "TestName"
```

Note: `GOPRIVATE=github.com/cdot65/*` is set in the Makefile. For manual go commands, export it or prefix the command.

## Architecture

**Terraform Plugin Framework** (not SDKv2) — uses `terraform-plugin-framework` for typed schemas, plan modifiers, validators, and `ResourceWithMoveState`.

```
main.go                         # provider server entry point
internal/provider/              # shared configuration, catalog composition, acceptance & CLI tests
internal/product/               # product definition, TopLevel/TypePrefix, opaque client slots
internal/products/catalog.go    # 5-product inventory
internal/products/platform/     # parent AIRS workspaces (MoveState), SCM IAM scopes & access policies
internal/products/runtime/      # workspace-scoped Runtime Security lifecycle, data sources, SDK adapter
internal/products/gateway/      # workspace-scoped Gateway management, egress allowlist, tags, slugs
internal/products/redteam/      # workspace-scoped Red Teaming lifecycle, adapters, native target inputs
internal/products/supplychain/  # unified SCSGs, Model Security (MoveState), GA artifact overrides/scans, legacy Skill Scanning
internal/tfutil/                # shared SDK error/outcome classification, verified delete, workspace scoping helpers
cmd/product-catalog/            # metadata for docs and schema consistency checks
```

**SDK dependency:** `github.com/cdot65/prisma-airs-go` (v0.10.0) — private repo, requires `GOPRIVATE=github.com/cdot65/*`. All SDK clients initialize with `WithoutResponseDefaults: true` for drift-accurate decoding.

**Auth model:** Provider config → env var fallback. OAuth2 `client_credentials` for all domains. Top-level `workspace_service_endpoint` and `iam_endpoint` live at provider root (deprecated `gateway.iam_endpoint` falls back when non-conflicting).

**Client initialization:** `provider.Configure()` resolves shared defaults, parent endpoints, and nested product endpoints. Each product constructs its SDK client; opaque product-owned slots are passed via `req.ProviderData`.

## Conventions

- Go 1.25.6 minimum (see `go.mod`)
- All resources implement `resource.Resource` + `resource.ResourceWithImportState`
- State migrations across renamed types use `resource.ResourceWithMoveState` (`prisma-airs_gateway_workspace` → `prisma-airs_workspace`, `prisma-airs_supply_chain_security_group` → `prisma-airs_supply_chain_model_security_group`)
- All data sources implement `datasource.DataSource`
- Test files: `*_test.go` alongside source, use `testAccProtoV6ProviderFactories`
- Acceptance tests gated by `TF_ACC=1` env var
- Resource naming: `prisma-airs_<resource>` for `platform` (`TopLevel: true`), `prisma-airs_<product>_<resource>` for product modules
- Schema field naming: snake_case matching Terraform conventions
- Never echo raw upstream HTTP response bodies or secrets in Terraform diagnostics

## CI/CD

- **ci.yml**: gofmt check, go vet, golangci-lint
- **test.yml**: `go test -race` matrix across Go versions
- **deploy-docs.yml**: Docusaurus checks (content, schema, typecheck, build, browser & Harness pixel parity) → GitHub Pages on push to main
- **release.yml**: GoReleaser for Terraform provider binary distribution

## Docs

Docusaurus site in `docs-site/`, authored guides in `docs-site/docs/`. For documentation changes, read `docs-site/docs/development/documentation.md` for schema generation and pinned Harness design checks. Complete `make docs-check` before declaring documentation changes verified. Existing public routes remain under cdot65.github.io/terraform-provider-prisma-airs/.

For Skill Scanning lifecycle changes, read `specs/skill-scanning-scope.md` for API ownership and `docs-site/docs/resources/skill-scanning-instance.md` for complete registration PUT semantics and write-only authorization codes.
