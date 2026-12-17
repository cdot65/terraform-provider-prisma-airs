package provider_test

import (
	"context"
	"testing"

	"github.com/cdot65/prisma-airs-provider/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
)

// TestV013StateFixturesRemainReadable locks backwards compatibility of persisted
// v0.13.0 JSON states across every resource touched by the SDK v0.10.0 port.
func TestV013StateFixturesRemainReadable(t *testing.T) {
	ctx := context.Background()
	server := providerserver.NewProtocol6(provider.New("test")())()
	schemas, err := server.GetProviderSchema(ctx, &tfprotov6.GetProviderSchemaRequest{})
	if err != nil {
		t.Fatal(err)
	}

	fixtures := []struct {
		typeName string
		rawJSON  string
	}{
		{
			typeName: "prisma-airs_gateway_workspace",
			rawJSON:  `{"id":"67dc591a-9bdf-4460-ac93-ab6e3c1ae250","name":"Application","scope_name":"tf_apps","scope_management":"managed","description":"prod","icon":null,"defaults":null,"rate_limits":null,"usage_limits":null,"scope_ownership_token":"tok123","scope_owned":true,"scope_binding_ready":true,"provisioning_stage":"ready","slug":"stable-slug","status":"active","created_at":"2026-10-03T00:00:00Z","last_updated_at":"2026-10-03T00:00:00Z"}`,
		},
		{
			typeName: "prisma-airs_runtime_custom_topic",
			rawJSON:  `{"id":"topic-1","topic_id":"topic-1","topic_name":"finance","description":"desc","examples":["ex1","ex2"],"created_at":"2026-10-03T00:00:00Z","updated_at":"2026-10-03T00:00:00Z"}`,
		},
		{
			typeName: "prisma-airs_runtime_api_key",
			rawJSON:  `{"id":"key-1","api_key_id":"key-1","api_key_name":"prod-key","api_key":"secret","auth_code":"auth-1","cust_env":"prod","cust_cloud_provider":"aws","cust_ai_agent_framework":null,"cust_app":"app-1","created_by":"terraform","status":"active","revoked":false,"created_at":"2026-10-03T00:00:00Z","expires_at":"2027-01-01T00:00:00Z","rotation_time_interval":90,"rotation_time_unit":"days"}`,
		},
		{
			typeName: "prisma-airs_runtime_customer_app",
			rawJSON:  `{"id":"app-1","customer_app_id":"app-1","app_name":"my-app","tsg_id":"123","model_name":"gpt-4","cloud_provider":"aws","environment":"prod","status":"active","created_by":"admin","updated_by":null,"agent_app":false,"ai_agent_framework":"","ai_sec_profile_name":"default"}`,
		},
		{
			typeName: "prisma-airs_red_team_target",
			rawJSON:  `{"id":"tgt-1","uuid":"tgt-1","name":"bot","description":"","target_type":"APPLICATION","connection_type":"CUSTOM","api_endpoint_type":"PUBLIC","network_broker_channel_uuid":null,"response_mode":"REST","openai":null,"hugging_face":null,"databricks":null,"bedrock":null,"custom":null,"rest":{"api_endpoint":"https://app.example.com/chat","request_headers":null,"request_body":null,"response_body":null,"response_key":"answer","stop_strings":null},"streaming":null,"adapter":null,"headers_auth":null,"basic_auth":null,"oauth2_auth":null,"unavailable_fields":[],"status":"ACTIVE","created_at":"2026-10-03T00:00:00Z","updated_at":"2026-10-03T00:00:00Z"}`,
		},
		{
			typeName: "prisma-airs_red_team_adapter",
			rawJSON:  `{"id":"adp-1","name":"my-adapter","description":"","script":"def run(p): return p","network_broker_channel_uuid":null,"variables":{},"validate":false,"validation_prompt":"Terraform adapter validation","status":"DRAFT","created_at":"2026-10-03T00:00:00Z","updated_at":"2026-10-03T00:00:00Z"}`,
		},
		{
			typeName: "prisma-airs_red_team_custom_prompt_set",
			rawJSON:  `{"id":"ps-1","uuid":"ps-1","name":"prompts","description":"","status":"ACTIVE","active":true,"archive":false,"created_at":"2026-10-03T00:00:00Z","updated_at":"2026-10-03T00:00:00Z"}`,
		},
		{
			typeName: "prisma-airs_supply_chain_security_group",
			rawJSON:  `{"id":"sg-1","uuid":"sg-1","name":"models","description":"","source_type":"LOCAL","state":"ACTIVE","created_at":"2026-10-03T00:00:00Z","updated_at":"2026-10-03T00:00:00Z"}`,
		},
		{
			typeName: "prisma-airs_gateway_integration",
			rawJSON:  `{"id":"int-1","slug":"int-slug","status":"active","created_at":"2026-10-03T00:00:00Z","last_updated_at":"2026-10-03T00:00:00Z","organisation_id":"org-1","name":"openai","ai_provider_id":"prov-fam-1","key":"sk-test","description":null,"configurations":null,"secret_mappings":null,"pricing_adjustments":null}`,
		},
		{
			typeName: "prisma-airs_gateway_provider",
			rawJSON:  `{"id":"prv-1","slug":"prv-slug","status":"active","created_at":"2026-10-03T00:00:00Z","last_updated_at":"2026-10-03T00:00:00Z","organisation_id":"org-1","workspace_id":"67dc591a-9bdf-4460-ac93-ab6e3c1ae250","name":"openai-ws","integration_id":"int-1","note":null,"usage_limits":null,"expires_at":null}`,
		},
		{
			typeName: "prisma-airs_gateway_mcp_integration",
			rawJSON:  `{"id":"mcpi-1","slug":"mcpi-slug","status":"active","created_at":"2026-10-03T00:00:00Z","last_updated_at":"2026-10-03T00:00:00Z","organisation_id":"org-1","name":"mcp-int","description":null,"url":"https://mcp.example.com","auth_type":"none","transport":"sse","configurations":null,"secret_mappings":null}`,
		},
		{
			typeName: "prisma-airs_gateway_mcp_server",
			rawJSON:  `{"id":"mcps-1","slug":"mcps-slug","status":"active","created_at":"2026-10-03T00:00:00Z","last_updated_at":"2026-10-03T00:00:00Z","organisation_id":"org-1","workspace_id":"67dc591a-9bdf-4460-ac93-ab6e3c1ae250","name":"mcp-srv","description":null,"mcp_integration_id":"mcpi-1"}`,
		},
	}

	for _, tc := range fixtures {
		t.Run(tc.typeName, func(t *testing.T) {
			resp, err := server.UpgradeResourceState(ctx, &tfprotov6.UpgradeResourceStateRequest{
				TypeName: tc.typeName,
				Version:  0,
				RawState: &tfprotov6.RawState{JSON: []byte(tc.rawJSON)},
			})
			if err != nil {
				t.Fatal(err)
			}
			for _, d := range resp.Diagnostics {
				if d.Severity == tfprotov6.DiagnosticSeverityError {
					t.Fatalf("upgrade error: %s: %s", d.Summary, d.Detail)
				}
			}
			resourceSchema := schemas.ResourceSchemas[tc.typeName]
			if resourceSchema == nil {
				t.Fatalf("missing resource schema for %s", tc.typeName)
			}
			if _, err := resp.UpgradedState.Unmarshal(resourceSchema.ValueType()); err != nil {
				t.Fatalf("failed to unmarshal upgraded state: %v", err)
			}
		})
	}
}
