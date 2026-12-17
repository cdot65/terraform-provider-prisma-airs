# prisma-airs_supply_chain_security_rules schema

Exact data source attributes for the updated provider. See [Provider reference](../index.md) for lifecycle guides and imports.

Fetches the catalog of Supply Chain / Model Security rules, optionally filtered by artifact type, generation, source type, or search query.

Presence flags describe the schema. Lifecycle guides specify validation rules, defaults, update behavior, and replacement conditions.

## Attributes

| Attribute | Type | Presence | Sensitive | Description |
| --- | --- | --- | --- | --- |
| `artifact_type` | `string` | optional | — | Optional artifact type filter (MODEL or SKILL). |
| `generation` | `number` | optional | — | Optional historical rule-catalog snapshot generation. |
| `rules` | `list(object)` | computed | — | List of security rules. |
| `search_query` | `string` | optional | — | Optional search query matching rule name or description. |
| `source_type` | `string` | optional | — | Optional compatible source type filter (LOCAL, HUGGING_FACE, S3, GCS, AZURE, ARTIFACTORY, GITLAB, ALL). |

### Attributes.rules

| Attribute | Type | Presence | Sensitive | Description |
| --- | --- | --- | --- | --- |
| `artifact_type` | `string` | computed | — | Artifact family for this rule (MODEL or SKILL), when reported. |
| `created_at` | `string` | computed | — | Creation timestamp. |
| `default_state` | `string` | computed | — | Default rule state (DISABLED, ALLOWING, BLOCKING). |
| `description` | `string` | computed | — | Rule description. |
| `name` | `string` | computed | — | Rule name. |
| `rule_type` | `string` | computed | — | Rule type (METADATA, ARTIFACT). |
| `source_type` | `string` | computed | — | Compatible source types (comma-separated). |
| `uuid` | `string` | computed | — | Rule UUID. |
