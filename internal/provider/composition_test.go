package provider

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/cdot65/prisma-airs-go/aisec/agentguard"
	gw "github.com/cdot65/prisma-airs-go/aisec/gateway"
	"github.com/cdot65/prisma-airs-go/aisec/modelsecurity"
	"github.com/cdot65/prisma-airs-go/aisec/redteam"
	airsruntime "github.com/cdot65/prisma-airs-go/aisec/runtime"
	"github.com/cdot65/prisma-airs-provider/internal/product"
	"github.com/cdot65/prisma-airs-provider/internal/products"
	"github.com/cdot65/prisma-airs-provider/internal/products/platform"
	"github.com/cdot65/prisma-airs-provider/internal/products/supplychain"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func configureFixtureRaw(t *testing.T, values map[string]string, endpoints map[string]map[string]string) provider.ConfigureResponse {
	t.Helper()
	ctx := context.Background()
	p := New("test")()
	var schema provider.SchemaResponse
	p.Schema(ctx, provider.SchemaRequest{}, &schema)
	blocks := map[string]types.Object{}
	for _, definition := range products.All() {
		if !definition.Implemented || len(definition.Endpoints) == 0 {
			continue
		}
		attrs := map[string]attr.Type{}
		vals := map[string]attr.Value{}
		for _, endpoint := range definition.Endpoints {
			attrs[endpoint.Name] = types.StringType
			vals[endpoint.Name] = types.StringNull()
			if value, ok := endpoints[definition.ID][endpoint.Name]; ok {
				vals[endpoint.Name] = types.StringValue(value)
			}
		}
		blocks[definition.ID] = types.ObjectNull(attrs)
		if _, ok := endpoints[definition.ID]; ok {
			blocks[definition.ID] = types.ObjectValueMust(attrs, vals)
		}
	}
	stringValue := func(name string) types.String {
		if value, ok := values[name]; ok {
			return types.StringValue(value)
		}
		return types.StringNull()
	}
	model := PrismaAIRSProviderModel{
		ClientID:                 stringValue("client_id"),
		ClientSecret:             stringValue("client_secret"),
		TsgID:                    stringValue("tsg_id"),
		TokenEndpoint:            stringValue("token_endpoint"),
		WorkspaceServiceEndpoint: stringValue("workspace_service_endpoint"),
		IAMEndpoint:              stringValue("iam_endpoint"),
		Runtime:                  blocks["runtime"],
		RedTeam:                  blocks["red_team"],
		SupplyChain:              blocks["supply_chain"],
		Gateway:                  blocks["gateway"],
	}
	state := tfsdk.State{Schema: schema.Schema}
	if diagnostics := state.Set(ctx, model); diagnostics.HasError() {
		t.Fatal(diagnostics)
	}
	var response provider.ConfigureResponse
	p.Configure(ctx, provider.ConfigureRequest{Config: tfsdk.Config{Schema: schema.Schema, Raw: state.Raw}}, &response)
	return response
}

func configureFixture(t *testing.T, values map[string]string, endpoints map[string]map[string]string) provider.ConfigureResponse {
	t.Helper()
	response := configureFixtureRaw(t, values, endpoints)
	if response.Diagnostics.HasError() {
		t.Fatal(response.Diagnostics)
	}
	return response
}

func TestProductCatalogMatchesProtocolSchema(t *testing.T) {
	ctx := context.Background()
	server := providerserver.NewProtocol6(New("test")())()
	response, err := server.GetProviderSchema(ctx, &tfprotov6.GetProviderSchemaRequest{})
	if err != nil {
		t.Fatal(err)
	}
	for _, diagnostic := range response.Diagnostics {
		if diagnostic.Severity == tfprotov6.DiagnosticSeverityError {
			t.Fatal(diagnostic.Detail)
		}
	}
	wantLabels := map[string]string{
		"platform":     "Platform & Workspaces",
		"runtime":      "AI Runtime Security",
		"red_team":     "AI Red Teaming",
		"gateway":      "AI Gateway",
		"supply_chain": "AI Supply Chain Security",
	}
	resources := map[string]bool{}
	sources := map[string]bool{}
	for _, definition := range products.All() {
		if wantLabels[definition.ID] != definition.Label {
			t.Errorf("unexpected product %s", definition.ID)
		}
		delete(wantLabels, definition.ID)
		metadata := definition.Metadata(ctx, "prisma-airs")
		if !definition.Implemented && (len(definition.Resources) > 0 || len(definition.DataSources) > 0 || len(definition.Endpoints) > 0 || definition.Configure != nil) {
			t.Error("unimplemented product accepts functionality")
		}
		for _, entry := range metadata.Resources {
			if resources[entry.Name] || response.ResourceSchemas[entry.Name] == nil || !strings.HasPrefix(entry.Name, definition.TypePrefix("prisma-airs")) {
				t.Errorf("invalid ownership: %s", entry.Name)
			}
			resources[entry.Name] = true
		}
		for _, entry := range metadata.DataSources {
			if sources[entry.Name] || response.DataSourceSchemas[entry.Name] == nil || !strings.HasPrefix(entry.Name, definition.TypePrefix("prisma-airs")) {
				t.Errorf("invalid ownership: %s", entry.Name)
			}
			sources[entry.Name] = true
		}
	}
	if len(wantLabels) != 0 || len(resources) != 35 || len(sources) != 39 || len(response.ResourceSchemas) != len(resources) || len(response.DataSourceSchemas) != len(sources) {
		t.Fatalf("catalog has missing or unclassified types: wantLabels=%v resources=%d sources=%d", wantLabels, len(resources), len(sources))
	}
	if !response.ResourceSchemas["prisma-airs_supply_chain_security_group"].Block.Deprecated {
		t.Error("prisma-airs_supply_chain_security_group must be marked deprecated in favor of prisma-airs_supply_chain_model_security_group")
	}
	if !response.ResourceSchemas["prisma-airs_gateway_workspace"].Block.Deprecated {
		t.Error("prisma-airs_gateway_workspace must be marked deprecated in favor of prisma-airs_workspace")
	}
	for _, dsName := range []string{"prisma-airs_gateway_workspace", "prisma-airs_gateway_workspaces"} {
		if !response.DataSourceSchemas[dsName].Block.Deprecated {
			t.Errorf("%s must be marked deprecated in favor of parent workspace data sources", dsName)
		}
	}
	if len(response.Provider.Block.Attributes) != 6 || len(response.Provider.Block.BlockTypes) != 4 {
		t.Fatalf("expected 6 shared provider attributes and 4 product blocks, got %d attrs and %d blocks", len(response.Provider.Block.Attributes), len(response.Provider.Block.BlockTypes))
	}
	for _, attribute := range response.Provider.Block.Attributes {
		if attribute.Name == "client_secret" && !attribute.Sensitive {
			t.Error("client secret must be sensitive")
		}
	}
	for _, block := range response.Provider.Block.BlockTypes {
		if block.TypeName == "gateway" {
			if len(block.Block.Attributes) != 3 {
				t.Error("Gateway requires data, admin and deprecated IAM endpoint settings")
			}
			for _, attr := range block.Block.Attributes {
				if attr.Name == "iam_endpoint" && !attr.Deprecated {
					t.Error("gateway.iam_endpoint must be marked deprecated in favor of top-level iam_endpoint")
				}
			}
		}
	}
}

func TestProductEndpointAndCredentialRouting(t *testing.T) {
	for _, name := range []string{"environment and omitted blocks", "explicit nested overrides", "partial nested overrides"} {
		explicit := name == "explicit nested overrides"
		t.Run(name, func(t *testing.T) {
			var lock sync.Mutex
			requests := map[string]int{}
			handler := func(label string) http.HandlerFunc {
				return func(w http.ResponseWriter, r *http.Request) {
					lock.Lock()
					requests[label]++
					lock.Unlock()
					w.Header().Set("Content-Type", "application/json")
					if label == "token" {
						if err := r.ParseForm(); err != nil {
							t.Error(err)
						}
						clientID, clientSecret, _ := r.BasicAuth()
						if clientID != "fixture-client" || clientSecret != "fixture-secret" || r.Form.Get("scope") != "tsg_id:fixture-tsg" {
							t.Error("shared credentials not forwarded")
						}
						_, _ = w.Write([]byte(`{"access_token":"fixture-token","token_type":"Bearer","expires_in":3600}`))
						return
					}
					if label == "workspace-service" && r.Header.Get("x-tsg-id") != "" {
						t.Error("Workspace Service must omit x-tsg-id header")
					}
					if label == "iam" && r.Header.Get("x-tsg-id") != "fixture-tsg" {
						t.Error("IAM shared TSG header missing")
					}
					if strings.HasPrefix(label, "gateway-") && r.Header.Get("x-tsg-id") != "fixture-tsg" {
						t.Error("Gateway shared TSG header missing")
					}
					if r.Header.Get("Authorization") != "Bearer fixture-token" {
						t.Error("token not used")
					}
					if label == "workspace-service" {
						_, _ = w.Write([]byte(`{"workspaces":[],"total_count":0,"limit":20,"offset":0}`))
						return
					}
					_, _ = w.Write([]byte(`{"count":0,"items":[],"data":[]}`))
				}
			}
			servers := map[string]*httptest.Server{}
			for _, label := range []string{"token", "workspace-service", "iam", "runtime", "red-data", "red-mgmt", "supply-data", "supply-mgmt", "gateway-data", "gateway-admin"} {
				servers[label] = httptest.NewServer(handler(label))
				t.Cleanup(servers[label].Close)
			}
			values := map[string]string{
				"client_id":                  "fixture-client",
				"client_secret":              "fixture-secret",
				"tsg_id":                     "fixture-tsg",
				"token_endpoint":             servers["token"].URL,
				"workspace_service_endpoint": servers["workspace-service"].URL,
				"iam_endpoint":               servers["iam"].URL,
			}
			envs := map[string]string{
				"PANW_MGMT_CLIENT_ID":               values["client_id"],
				"PANW_MGMT_CLIENT_SECRET":           values["client_secret"],
				"PANW_MGMT_TSG_ID":                  values["tsg_id"],
				"PANW_MGMT_TOKEN_ENDPOINT":          values["token_endpoint"],
				"PANW_WORKSPACE_SERVICE_ENDPOINT":   servers["workspace-service"].URL,
				"PANW_IAM_ENDPOINT":                 servers["iam"].URL,
				"PANW_MGMT_ENDPOINT":                servers["runtime"].URL,
				"PANW_RED_TEAM_DATA_ENDPOINT":       servers["red-data"].URL,
				"PANW_RED_TEAM_MGMT_ENDPOINT":       servers["red-mgmt"].URL,
				"PANW_MODEL_SEC_DATA_ENDPOINT":      servers["supply-data"].URL,
				"PANW_MODEL_SEC_MGMT_ENDPOINT":      servers["supply-mgmt"].URL,
				"PANW_AI_GW_DATA_ENDPOINT":          servers["gateway-data"].URL,
				"PANW_AI_GW_ADMIN_ENDPOINT":         servers["gateway-admin"].URL,
				"PANW_SKILL_SCANNING_DATA_ENDPOINT": servers["supply-data"].URL,
				"PANW_SKILL_SCANNING_MGMT_ENDPOINT": servers["supply-mgmt"].URL,
			}
			for key, value := range envs {
				if explicit {
					t.Setenv(key, "wrong-environment-value")
				} else {
					t.Setenv(key, value)
				}
			}
			var settings map[string]map[string]string
			if explicit {
				settings = map[string]map[string]string{"runtime": {"mgmt_endpoint": servers["runtime"].URL}, "red_team": {"data_endpoint": servers["red-data"].URL, "mgmt_endpoint": servers["red-mgmt"].URL}, "supply_chain": {"data_endpoint": servers["supply-data"].URL, "mgmt_endpoint": servers["supply-mgmt"].URL, "skill_scanning_data_endpoint": servers["supply-data"].URL, "skill_scanning_mgmt_endpoint": servers["supply-mgmt"].URL}, "gateway": {"data_endpoint": servers["gateway-data"].URL, "admin_endpoint": servers["gateway-admin"].URL}}
			} else {
				values = nil
				if name == "partial nested overrides" {
					t.Setenv("PANW_RED_TEAM_MGMT_ENDPOINT", "wrong-environment-value")
					t.Setenv("PANW_MODEL_SEC_MGMT_ENDPOINT", "wrong-environment-value")
					t.Setenv("PANW_AI_GW_ADMIN_ENDPOINT", "wrong-environment-value")
					settings = map[string]map[string]string{"runtime": {}, "red_team": {"mgmt_endpoint": servers["red-mgmt"].URL}, "supply_chain": {"mgmt_endpoint": servers["supply-mgmt"].URL}, "gateway": {"admin_endpoint": servers["gateway-admin"].URL}}
				}
			}
			configured := configureFixture(t, values, settings)
			if len(requests) != 0 {
				t.Fatal("Configure must not perform network operations")
			}
			data := configured.ResourceData.(product.Data)
			ctx := context.Background()
			plat := data["platform"].(*platform.Client)
			if _, err := plat.Workspaces.List(ctx, gw.WorkspaceServiceListOptions{}); err != nil {
				t.Fatal(err)
			}
			if _, err := plat.IAM.Scopes.List(ctx); err != nil {
				t.Fatal(err)
			}
			runtime := data["runtime"].(*airsruntime.Client)
			red := data["red_team"].(*redteam.Client)
			supply := data["supply_chain"].(*supplychain.Clients).Models
			if _, err := runtime.DlpProfiles.List(ctx, airsruntime.ListOpts{}); err != nil {
				t.Fatal(err)
			}
			if _, err := red.Targets.List(ctx, redteam.TargetListOpts{}); err != nil {
				t.Fatal(err)
			}
			if _, err := red.Scans.List(ctx, redteam.ScanListOpts{}); err != nil {
				t.Fatal(err)
			}
			if _, err := supply.SecurityGroups.List(ctx, modelsecurity.GroupListOpts{}); err != nil {
				t.Fatal(err)
			}
			if _, err := supply.Scans.List(ctx, modelsecurity.ScanListOpts{}); err != nil {
				t.Fatal(err)
			}

			skills := data["supply_chain"].(*supplychain.Clients).Skills
			if _, err := skills.Rules.List(ctx, agentguard.ListOpts{}); err != nil {
				t.Fatal(err)
			}
			if _, err := skills.Scans.List(ctx, agentguard.ScanListOpts{}); err != nil {
				t.Fatal(err)
			}
			for _, definition := range products.All() {
				if definition.ID != "gateway" {
					continue
				}
				for _, index := range []int{0, 2} {
					source := definition.DataSources[index].New()
					var sr datasource.SchemaResponse
					source.Schema(ctx, datasource.SchemaRequest{}, &sr)
					attrs := map[string]attr.Value{}
					ts := map[string]attr.Type{}
					for key, a := range sr.Schema.Attributes {
						ts[key] = a.GetType()
						v, e := ts[key].ValueFromTerraform(ctx, tftypes.NewValue(ts[key].TerraformType(ctx), nil))
						if e != nil {
							t.Fatal(e)
						}
						attrs[key] = v
					}
					if _, ok := attrs["workspace_id"]; ok {
						attrs["workspace_id"] = types.StringValue("67dc591a-9bdf-4460-ac93-ab6e3c1ae250")
					}
					model := types.ObjectValueMust(ts, attrs)
					state := tfsdk.State{Schema: sr.Schema}
					if d := state.Set(ctx, model); d.HasError() {
						t.Fatal(d)
					}
					var cr datasource.ConfigureResponse
					source.(datasource.DataSourceWithConfigure).Configure(ctx, datasource.ConfigureRequest{ProviderData: data}, &cr)
					if cr.Diagnostics.HasError() {
						t.Fatal(cr.Diagnostics)
					}
					rr := datasource.ReadResponse{State: tfsdk.State{Schema: sr.Schema}}
					source.Read(ctx, datasource.ReadRequest{Config: tfsdk.Config{Schema: sr.Schema, Raw: state.Raw}}, &rr)
					if rr.Diagnostics.HasError() {
						t.Fatal(rr.Diagnostics)
					}
				}
			}
			for _, label := range []string{"token", "workspace-service", "iam", "runtime", "red-data", "red-mgmt", "supply-data", "supply-mgmt", "gateway-data", "gateway-admin"} {
				if requests[label] == 0 {
					t.Errorf("endpoint %s not reached", label)
				}
			}
			// Exercise every framework Configure callback, including a deliberately
			// wrong product slot: a generic client bag must not silently cross-wire SDKs.
			for _, definition := range products.All() {
				for _, entry := range definition.Resources {
					r := entry.New().(resource.ResourceWithConfigure)
					var ok resource.ConfigureResponse
					r.Configure(ctx, resource.ConfigureRequest{ProviderData: configured.ResourceData}, &ok)
					if ok.Diagnostics.HasError() {
						t.Fatal(ok.Diagnostics)
					}
					wrong := product.Data{definition.ID: "wrong SDK type"}
					var bad resource.ConfigureResponse
					r.Configure(ctx, resource.ConfigureRequest{ProviderData: wrong}, &bad)
					if !bad.Diagnostics.HasError() {
						t.Error("wrong SDK type accepted")
					}
				}
				for _, entry := range definition.DataSources {
					d := entry.New().(datasource.DataSourceWithConfigure)
					var ok datasource.ConfigureResponse
					d.Configure(ctx, datasource.ConfigureRequest{ProviderData: configured.DataSourceData}, &ok)
					if ok.Diagnostics.HasError() {
						t.Fatal(ok.Diagnostics)
					}
					var invalid datasource.ConfigureResponse
					d.Configure(ctx, datasource.ConfigureRequest{ProviderData: product.Data{definition.ID: "wrong SDK type"}}, &invalid)
					if !invalid.Diagnostics.HasError() {
						t.Error("wrong SDK type accepted by data source")
					}

				}
			}
		})
	}
}

func TestMissingCredentialsAreReportedByUsedProduct(t *testing.T) {
	for _, key := range []string{"PANW_MGMT_CLIENT_ID", "PANW_MGMT_CLIENT_SECRET", "PANW_MGMT_TSG_ID"} {
		t.Setenv(key, "")
	}
	configured := configureFixture(t, nil, nil)
	if len(configured.ResourceData.(product.Data)) != 0 {
		t.Fatal("incomplete credentials constructed clients")
	}
	for _, definition := range products.All() {
		for _, entry := range definition.Resources {
			var response resource.ConfigureResponse
			entry.New().(resource.ResourceWithConfigure).Configure(context.Background(), resource.ConfigureRequest{ProviderData: configured.ResourceData}, &response)
			if !response.Diagnostics.HasError() || !strings.Contains(response.Diagnostics.Errors()[0].Summary(), definition.Label) {
				t.Errorf("missing product diagnostic: %s", definition.ID)
			}
		}
	}
}

// Validation calls Configure before a real provider configuration is available.
// Exercise the public framework callbacks rather than mirrored client helpers.
func TestConfigureBeforeProviderConfiguration(t *testing.T) {
	ctx := context.Background()
	for _, definition := range products.All() {
		for _, entry := range definition.Resources {
			r := entry.New().(resource.ResourceWithConfigure)
			var pending resource.ConfigureResponse
			r.Configure(ctx, resource.ConfigureRequest{ProviderData: nil}, &pending)
			if pending.Diagnostics.HasError() {
				t.Fatal(pending.Diagnostics)
			}
			var invalid resource.ConfigureResponse
			r.Configure(ctx, resource.ConfigureRequest{ProviderData: "invalid provider data"}, &invalid)
			if !invalid.Diagnostics.HasError() {
				t.Error("untyped provider data accepted")
			}
		}
		for _, entry := range definition.DataSources {
			d := entry.New().(datasource.DataSourceWithConfigure)
			var pending datasource.ConfigureResponse
			d.Configure(ctx, datasource.ConfigureRequest{ProviderData: nil}, &pending)
			if pending.Diagnostics.HasError() {
				t.Fatal(pending.Diagnostics)
			}
			var invalid datasource.ConfigureResponse
			d.Configure(ctx, datasource.ConfigureRequest{ProviderData: "invalid provider data"}, &invalid)
			if !invalid.Diagnostics.HasError() {
				t.Error("untyped provider data accepted")
			}
		}
	}
}

func TestImplementedProductsHaveConfigurationModels(t *testing.T) {
	fields := map[string]bool{}
	model := reflect.TypeOf(PrismaAIRSProviderModel{})
	for i := 0; i < model.NumField(); i++ {
		fields[model.Field(i).Tag.Get("tfsdk")] = true
	}
	for _, definition := range products.All() {
		if definition.Implemented && len(definition.Endpoints) > 0 && !fields[definition.ID] {
			t.Errorf("missing configuration model for %s", definition.ID)
		}
	}
}

func TestParentIAMEndpointPrecedenceAndConflict(t *testing.T) {
	base := map[string]string{
		"client_id":      "fixture-client",
		"client_secret":  "fixture-secret",
		"tsg_id":         "fixture-tsg",
		"token_endpoint": "http://127.0.0.1:1/token",
	}

	// Conflicting explicit top-level iam_endpoint and gateway.iam_endpoint must fail fast.
	conflictValues := map[string]string{
		"client_id":      base["client_id"],
		"client_secret":  base["client_secret"],
		"tsg_id":         base["tsg_id"],
		"token_endpoint": base["token_endpoint"],
		"iam_endpoint":   "https://iam-top.example.com",
	}
	resp := configureFixtureRaw(t, conflictValues, map[string]map[string]string{
		"gateway": {"iam_endpoint": "https://iam-gw.example.com"},
	})
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected error when both iam_endpoint and gateway.iam_endpoint are configured with different values")
	}

	// Matching values or legacy gateway.iam_endpoint alone must succeed without error.
	sameResp := configureFixtureRaw(t, conflictValues, map[string]map[string]string{
		"gateway": {"iam_endpoint": "https://iam-top.example.com"},
	})
	if sameResp.Diagnostics.HasError() {
		t.Fatalf("matching iam_endpoint and gateway.iam_endpoint should succeed: %v", sameResp.Diagnostics)
	}

	// Legacy gateway.iam_endpoint fallback must still route IAM calls cleanly.
	var iamHits int
	tokenSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"tok","token_type":"Bearer","expires_in":3600}`))
	}))
	t.Cleanup(tokenSrv.Close)
	adminSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"ws-1","name":"App","slug":"app","scope_name":"s1","description":null,"icon":null,"defaults":null,"usage_limits":null,"rate_limits":null,"status":"active","is_default":0,"organisation_id":"fixture-tsg","created_at":"2026-01-01T00:00:00Z","last_updated_at":"2026-01-01T00:00:00Z"}`))
	}))
	t.Cleanup(adminSrv.Close)
	iamSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		iamHits++
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"name":"s1","description":"","resources":[],"tsg_id":"fixture-tsg","id":"s1:fixture-tsg"}`))
	}))
	t.Cleanup(iamSrv.Close)

	invokeGatewayWorkspaceImport := func(configured provider.ConfigureResponse) {
		t.Helper()
		ctx := context.Background()
		for _, def := range products.All() {
			if def.ID != "gateway" {
				continue
			}
			for _, entry := range def.Resources {
				res := entry.New()
				var meta resource.MetadataResponse
				res.Metadata(ctx, resource.MetadataRequest{ProviderTypeName: "prisma-airs"}, &meta)
				if meta.TypeName != "prisma-airs_gateway_workspace" {
					continue
				}
				var sr resource.SchemaResponse
				res.Schema(ctx, resource.SchemaRequest{}, &sr)
				var cr resource.ConfigureResponse
				res.(resource.ResourceWithConfigure).Configure(ctx, resource.ConfigureRequest{ProviderData: configured.ResourceData}, &cr)
				if cr.Diagnostics.HasError() {
					t.Fatal(cr.Diagnostics)
				}
				imp := resource.ImportStateResponse{State: tfsdk.State{Schema: sr.Schema}}
				res.(resource.ResourceWithImportState).ImportState(ctx, resource.ImportStateRequest{ID: "ws-1/s1"}, &imp)
				if imp.Diagnostics.HasError() {
					t.Fatal(imp.Diagnostics)
				}
				return
			}
		}
		t.Fatal("gateway_workspace resource not found")
	}

	t.Setenv("PANW_IAM_ENDPOINT", "http://127.0.0.1:1")
	fallbackValues := map[string]string{
		"client_id":      base["client_id"],
		"client_secret":  base["client_secret"],
		"tsg_id":         base["tsg_id"],
		"token_endpoint": tokenSrv.URL,
	}
	configured := configureFixture(t, fallbackValues, map[string]map[string]string{
		"gateway": {"admin_endpoint": adminSrv.URL, "iam_endpoint": iamSrv.URL},
	})
	invokeGatewayWorkspaceImport(configured)
	if iamHits != 1 {
		t.Fatalf("expected legacy gateway.iam_endpoint fallback to hit IAM mock once, got %d", iamHits)
	}

	// Top-level iam_endpoint must override PANW_IAM_ENDPOINT and route IAM calls cleanly.
	topValues := map[string]string{
		"client_id":      base["client_id"],
		"client_secret":  base["client_secret"],
		"tsg_id":         base["tsg_id"],
		"token_endpoint": tokenSrv.URL,
		"iam_endpoint":   iamSrv.URL,
	}
	configuredTop := configureFixture(t, topValues, map[string]map[string]string{
		"gateway": {"admin_endpoint": adminSrv.URL},
	})
	invokeGatewayWorkspaceImport(configuredTop)
	if iamHits != 2 {
		t.Fatalf("expected top-level iam_endpoint to hit IAM mock, got %d total hits", iamHits)
	}
}

// TestDeprecatedTypesHaveReplacementSchemaParity prevents deprecating any resource
// while silently dropping configurable or exported attributes without a non-deprecated
// replacement or companion resource.
func TestDeprecatedTypesHaveReplacementSchemaParity(t *testing.T) {
	ctx := context.Background()
	server := providerserver.NewProtocol6(New("test")())()
	resp, err := server.GetProviderSchema(ctx, &tfprotov6.GetProviderSchemaRequest{})
	if err != nil {
		t.Fatal(err)
	}

	// Each deprecated resource maps to the non-deprecated replacement + companion resources
	// that together cover 100% of its configurable and exported attributes, plus any explicit
	// renamed attribute mapping.
	resourceReplacements := map[string]struct {
		targets []string
		renames map[string]string
	}{
		"prisma-airs_gateway_workspace": {
			targets: []string{"prisma-airs_workspace", "prisma-airs_gateway_workspace_settings"},
			renames: map[string]string{"last_updated_at": "updated_at"},
		},
		"prisma-airs_supply_chain_security_group": {
			targets: []string{"prisma-airs_supply_chain_model_security_group"},
		},
	}

	for name, rSchema := range resp.ResourceSchemas {
		if !rSchema.Block.Deprecated {
			continue
		}
		spec, ok := resourceReplacements[name]
		if !ok {
			t.Fatalf("deprecated resource %q has no registered replacement parity check in TestDeprecatedTypesHaveReplacementSchemaParity", name)
		}
		covered := map[string]bool{}
		for _, target := range spec.targets {
			targetSchema, exists := resp.ResourceSchemas[target]
			if !exists {
				t.Fatalf("replacement %q for deprecated resource %q does not exist", target, name)
			}
			if targetSchema.Block.Deprecated {
				t.Fatalf("replacement %q for deprecated resource %q is itself deprecated", target, name)
			}
			for _, a := range targetSchema.Block.Attributes {
				covered[a.Name] = true
			}
		}
		for _, attr := range rSchema.Block.Attributes {
			if covered[attr.Name] {
				continue
			}
			if renamed, hasRename := spec.renames[attr.Name]; hasRename && covered[renamed] {
				continue
			}
			t.Errorf("deprecated resource %q attribute %q (required=%v optional=%v computed=%v) has no non-deprecated replacement across %v",
				name, attr.Name, attr.Required, attr.Optional, attr.Computed, spec.targets)
		}
	}

	// Verify deprecated data sources also account for every input and output attribute.
	dataSourceReplacements := map[string]struct {
		dataSources []string
		resources   []string
		renames     map[string]string
		superseded  map[string]string
	}{
		"prisma-airs_gateway_workspace": {
			dataSources: []string{"prisma-airs_workspace"},
			resources:   []string{"prisma-airs_gateway_workspace_settings"},
			renames: map[string]string{
				"workspace_id":    "id",
				"last_updated_at": "updated_at",
			},
		},
		"prisma-airs_gateway_workspaces": {
			dataSources: []string{"prisma-airs_workspaces"},
			superseded: map[string]string{
				"status":   "AIRS Workspace Service records are non-archivable; filter by name or exact_name instead",
				"has_more": "Replaced by explicit limit/offset pagination and total_count on data.prisma-airs_workspaces",
				"complete": "Replaced by explicit limit/offset pagination and total_count on data.prisma-airs_workspaces",
			},
		},
	}

	for name, dsSchema := range resp.DataSourceSchemas {
		if !dsSchema.Block.Deprecated {
			continue
		}
		spec, ok := dataSourceReplacements[name]
		if !ok {
			t.Fatalf("deprecated data source %q has no registered replacement parity check in TestDeprecatedTypesHaveReplacementSchemaParity", name)
		}
		covered := map[string]bool{}
		for _, target := range spec.dataSources {
			targetSchema, exists := resp.DataSourceSchemas[target]
			if !exists {
				t.Fatalf("replacement data source %q for deprecated data source %q does not exist", target, name)
			}
			if targetSchema.Block.Deprecated {
				t.Fatalf("replacement data source %q for deprecated data source %q is itself deprecated", target, name)
			}
			for _, a := range targetSchema.Block.Attributes {
				covered[a.Name] = true
			}
		}
		for _, target := range spec.resources {
			targetSchema, exists := resp.ResourceSchemas[target]
			if !exists {
				t.Fatalf("companion resource %q for deprecated data source %q does not exist", target, name)
			}
			if targetSchema.Block.Deprecated {
				t.Fatalf("companion resource %q for deprecated data source %q is itself deprecated", target, name)
			}
			for _, a := range targetSchema.Block.Attributes {
				covered[a.Name] = true
			}
		}
		for _, attr := range dsSchema.Block.Attributes {
			if covered[attr.Name] {
				continue
			}
			if renamed, hasRename := spec.renames[attr.Name]; hasRename && covered[renamed] {
				continue
			}
			if _, ok := spec.superseded[attr.Name]; ok {
				continue
			}
			t.Errorf("deprecated data source %q attribute %q has no non-deprecated replacement across data sources %v / resources %v",
				name, attr.Name, spec.dataSources, spec.resources)
		}
	}
}
