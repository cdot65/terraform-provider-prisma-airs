---
title: Examples
slug: /examples
---

Choose a product, load its credentials from your secret store, and follow a configuration through plan, apply, use, and cleanup. Start with a complete project when you want a working directory; use the focused configurations below to learn an individual provider concept.

## Provider-checkout examples (v0.14.0)

The provider repository's [`examples/`](repository-configurations.md) directory ships validated v0.14.0 configurations covering every resource:

| Directory | What you configure |
| --- | --- |
| [`examples/complete/`](https://github.com/cdot65/terraform-provider-prisma-airs/tree/main/examples/complete) | All **32 active resources** across Platform & Workspaces, Runtime Security, Red Teaming, AI Gateway, and Supply Chain Security |
| [`examples/platform/`](https://github.com/cdot65/terraform-provider-prisma-airs/tree/main/examples/platform) | Parent `prisma-airs_workspace` (`managed` & `external`), `prisma-airs_iam_access_policy`, discovery, and `moved {}` migration |
| [`examples/gateway/`](https://github.com/cdot65/terraform-provider-prisma-airs/tree/main/examples/gateway) | Egress allowlists, tagged custom-slug integrations, bindings, providers, guardrails, routing configs, usage/rate limits, API keys, and optional MCP |
| [`examples/runtime/`](https://github.com/cdot65/terraform-provider-prisma-airs/tree/main/examples/runtime) | Workspace-scoped (`scope_name`) custom topics, directional and DLP-bound security profiles, and optional Runtime API keys |
| [`examples/red-team/`](https://github.com/cdot65/terraform-provider-prisma-airs/tree/main/examples/red-team) | Workspace-scoped (`scope_name`) prompt sets, REST/OpenAI targets, draft Python adapters, and adapter discovery |
| [`examples/agent-security/`](https://github.com/cdot65/terraform-provider-prisma-airs/tree/main/examples/agent-security) | GA Supply Chain Security Groups (`skill_security_group {}`), `data.prisma-airs_supply_chain_group_rule_instances`, rule enforcement, and `SKILL` overrides |
| [`examples/model-security/`](https://github.com/cdot65/terraform-provider-prisma-airs/tree/main/examples/model-security) | Unified `prisma-airs_supply_chain_group` (`HUGGING_FACE` + `S3`), standalone `prisma-airs_supply_chain_model_security_group`, and `MODEL` rule/scan discovery |

## Complete product projects

The [public examples repository](https://github.com/cdot65/prisma-airs-terraform-examples) contains independent Terraform roots with their own getting-started guides and sanitized live results.

| Product | What you configure |
| --- | --- |
| [AI Runtime Security](https://github.com/cdot65/prisma-airs-terraform-examples/tree/main/examples/ai-runtime-security) | A policy/topic, optional scanning key, and protected import-only application |
| [AI Red Teaming](https://github.com/cdot65/prisma-airs-terraform-examples/tree/main/examples/ai-red-teaming) | An authenticated application target and prompt-set container |
| [AI Gateway](https://github.com/cdot65/prisma-airs-terraform-examples/tree/main/examples/ai-gateway) | Existing or owned workspace, model connections, AIRS checks, four routing patterns, application keys, policies, and optional platform features |
| [AI Supply Chain Security](https://github.com/cdot65/prisma-airs-terraform-examples/tree/main/examples/ai-supply-chain-security) | Model Security groups and Skill Scanning policy, trust, onboarding, and result discovery |

Each project has its own prerequisites and state. Apply the product you need; applying all four is unnecessary.

## Focused configurations

These complete inline configurations use the [released provider](../getting-started/installation.md). They register and manage configuration; apply does not start model scans, Red Team assessments, or Gateway inference requests.

| Example | What it teaches | Access |
| --- | --- | --- |
| [Workspaces & Supply Chain](workspaces-and-supply-chain.md) | Parent workspaces, IAM access policies, cross-product `workspace_id` scoping, Gateway allowlists/tags/slugs, and unified Supply Chain groups (v0.14.0) | Platform/IAM and product management |
| [Runtime policy](runtime-policy.md) | Topic references and versioned security profiles | Runtime management |
| [Adapters](red-team-adapters.md) | Script ownership, deliberate broker execution, discovery, and secret-preserving adoption (upcoming release) | Existing compatible Network Broker |
| [Directional security profile](directional-security-profile.md) | Four inspection directions, confidence severities, and captured live lifecycle results | Runtime management; provider build with Go SDK v0.9.0 support |
| [Native targets](native-targets.md) | Seven native connection families and payload templates | Red Team management |
| [Gateway workspaces](gateway-workspaces.md) | Dedicated/external IAM scope ownership and native workspace settings | Gateway admin/IAM and existing role grants |
| [Skill Scanning policy](skill-scanning.md) | Adopted rule baselines and immutable fingerprint trust | Skill Scanning management |
| [Skill Scanning onboarding](skill-onboarding.md) | Full registration PUT and protected write-only inputs | Explicit tenant onboarding ownership; Terraform 1.11+ |
| [Gateway](gateway.md) | Integration → workspace binding → provider → routing config | Gateway management and an existing workspace |
| [Model Security](model-security.md) | Groups and read-only rule discovery | Licensed Model Security |
| [Repository configurations](repository-configurations.md) | All 11 validated provider-checkout roots (`examples/complete/`, domain folders) and standalone product projects | Services used by each configuration |

## Read the configuration

Examples use short `# Concept: purpose` comments at dependency and product boundaries. Nested objects and lists are expanded so request shapes, references, and sensitive inputs are easy to follow. Variable descriptions and surrounding guide text explain individual inputs.

Load OAuth credentials outside the HCL. Review a saved plan before applying, then check for a stable post-apply plan. Cleanup accounts for [revision history, archives, tombstones, and key/app cascades](../guides/import-and-state.md).

The public projects pin provider 0.10.0 and map every current resource/data source in their [release coverage table](https://github.com/cdot65/prisma-airs-terraform-examples/blob/main/docs/resource-coverage.md). Optional lessons state their entitlement, ownership, and validation limits.
