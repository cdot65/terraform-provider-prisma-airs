package redteam

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/cdot65/prisma-airs-go/aisec"
	"github.com/cdot65/prisma-airs-go/aisec/redteam"
	rtschema "github.com/cdot65/prisma-airs-go/aisec/redteam/schema"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestTargetImportRecoversObservablePayloadsAndAllowsReadOnlyConfig(t *testing.T) {
	model := targetFixtureModel("openai", nil)
	target := &rtschema.TargetRedact{UUID: "fixture", Name: "fixture", ConnectionType: aisec.Value(rtschema.TargetConnectionTypeOpenai), ResponseMode: aisec.Value(rtschema.ResponseModeRest), ConnectionParams: aisec.Value(rtschema.TargetRedactConnectionParams(`{"target_connection_config":{"api_key":"********","model_name":"model"},"request_json":{"prompt":"{INPUT}","nullable":null},"response_json":{"output":"{RESPONSE}"},"response_key":"output"}`))}
	var d diag.Diagnostics
	mapTargetDetailsToState(context.Background(), target, &model, &d)
	if d.HasError() {
		t.Fatal(d)
	}
	if model.OpenAI.Attributes()["request_body"].IsNull() || model.OpenAI.Attributes()["response_body"].IsNull() {
		t.Fatal("observable payloads lost during import")
	}
	if !model.OpenAI.Attributes()["api_key"].IsNull() {
		t.Fatal("masked secret imported")
	}
	validateTargetConfig(&model, &d)
	if d.HasError() {
		t.Fatal("read-only imported config must validate", d)
	}
	targetRequest(&model, &d)
	if !d.HasError() {
		t.Fatal("incomplete write was allowed")
	}
}

func TestTargetRedactedHeadersBlockIncompleteMetadataUpdates(t *testing.T) {
	model := targetFixtureModel("rest", nil)
	remote := &rtschema.TargetRedact{UUID: "fixture", Name: "fixture", ConnectionType: aisec.Value(rtschema.TargetConnectionTypeCustom), ResponseMode: aisec.Value(rtschema.ResponseModeRest), ConnectionParams: aisec.Value(rtschema.TargetRedactConnectionParams(`{"api_endpoint":"https://example.com","request_json":{"prompt":"{INPUT}"},"response_json":{"output":"{RESPONSE}"},"response_key":"output","request_headers":{"Authorization":"********"}}`))}
	var d diag.Diagnostics
	mapTargetDetailsToState(context.Background(), remote, &model, &d)
	if d.HasError() {
		t.Fatal(d)
	}
	if len(model.UnavailableFields.Elements()) != 1 || !model.Rest.Attributes()["request_headers"].IsNull() {
		t.Fatal("redacted header observation was lost or imported as a credential")
	}
	plan := model
	plan.Description = types.StringValue("edited metadata")
	validateTargetUnavailable(&model, &plan, &d)
	if !d.HasError() {
		t.Fatal("metadata update could omit the redacted header")
	}
	attrs := plan.Rest.Attributes()
	attrs["request_headers"] = types.MapValueMust(types.StringType, map[string]attr.Value{"Authorization": types.StringValue("original-value")})
	plan.Rest = types.ObjectValueMust(targetObjectTypes("rest"), attrs)
	d = nil
	validateTargetUnavailable(&model, &plan, &d)
	targetRequest(&plan, &d)
	if d.HasError() {
		t.Fatal("complete inputs rejected", d)
	}
}

func TestImportedEmptyStreamingStopFieldsAllowObservationButBlockWrites(t *testing.T) {
	payload := types.DynamicValue(types.ObjectValueMust(map[string]attr.Type{}, map[string]attr.Value{}))
	model := targetFixtureModel("streaming", map[string]attr.Value{"api_endpoint": types.StringValue("https://example.com"), "request_body": payload, "response_body": payload, "response_key": types.StringValue("output"), "response_stop_key": types.StringValue(""), "response_stop_value": types.StringValue("")})
	var d diag.Diagnostics
	validateTargetConfig(&model, &d)
	if d.HasError() {
		t.Fatal("observed stop fields rejected", d)
	}
	targetRequest(&model, &d)
	if !d.HasError() {
		t.Fatal("empty stop fields reached write path")
	}
}

func TestTargetMaskedTypedCollectionsBlockWrites(t *testing.T) {
	for name, collection := range map[string]attr.Value{
		"list": types.ListValueMust(types.StringType, []attr.Value{types.StringValue("********")}),
		"set":  types.SetValueMust(types.StringType, []attr.Value{types.StringValue("********")}),
	} {
		t.Run(name, func(t *testing.T) {
			payload := types.DynamicValue(types.ObjectValueMust(map[string]attr.Type{"messages": collection.Type(context.Background())}, map[string]attr.Value{"messages": collection}))
			model := targetFixtureModel("rest", map[string]attr.Value{"api_endpoint": types.StringValue("https://example.com"), "request_body": payload, "response_body": payload, "response_key": types.StringValue("output")})
			var d diag.Diagnostics
			targetRequest(&model, &d)
			if !d.HasError() {
				t.Fatal("masked typed collection reached write path")
			}
		})
	}
}

func TestTargetRedactedLeavesCannotBeOmittedOnUpdate(t *testing.T) {
	model := targetFixtureModel("rest", nil)
	remote := &rtschema.TargetRedact{UUID: "fixture", Name: "fixture", ConnectionType: aisec.Value(rtschema.TargetConnectionTypeCustom), ResponseMode: aisec.Value(rtschema.ResponseModeRest), ConnectionParams: aisec.Value(rtschema.TargetRedactConnectionParams(`{"api_endpoint":"https://example.com","request_json":{"messages":[{"api/key~name":"********"}]},"response_json":{"output":"{RESPONSE}"},"response_key":"output","request_headers":{"Authorization":"********"}}`))}
	var d diag.Diagnostics
	mapTargetDetailsToState(context.Background(), remote, &model, &d)
	if d.HasError() {
		t.Fatal(d)
	}
	payload := func(credential attr.Value) types.Dynamic {
		entry := types.ObjectValueMust(map[string]attr.Type{"api/key~name": credential.Type(context.Background())}, map[string]attr.Value{"api/key~name": credential})
		messages := types.TupleValueMust([]attr.Type{entry.Type(context.Background())}, []attr.Value{entry})
		return types.DynamicValue(types.ObjectValueMust(map[string]attr.Type{"messages": messages.Type(context.Background())}, map[string]attr.Value{"messages": messages}))
	}
	for _, family := range []string{"rest", "custom", "streaming"} {
		for _, headers := range []map[string]attr.Value{{}, {"X-Unrelated": types.StringValue("value")}, {"Authorization": types.StringValue("")}, {"Authorization": types.StringValue("original")}} {
			for _, body := range []types.Dynamic{types.DynamicValue(types.ObjectValueMust(map[string]attr.Type{}, map[string]attr.Value{})), payload(types.StringNull()), payload(types.StringValue("")), payload(types.StringValue("original"))} {
				plan := model
				attrs := model.Rest.Attributes()
				attrs["request_headers"] = types.MapValueMust(types.StringType, headers)
				attrs["request_body"] = body
				plan.Rest = types.ObjectNull(targetObjectTypes("rest"))
				if family == "streaming" {
					attrs["response_stop_key"] = types.StringValue("done")
					attrs["response_stop_value"] = types.StringValue("true")
				}
				*plan.blocks()[family] = types.ObjectValueMust(targetObjectTypes(family), attrs)
				var guard diag.Diagnostics
				validateTargetUnavailable(&model, &plan, &guard)
				complete := headers["Authorization"] != nil && headers["Authorization"].Equal(types.StringValue("original")) && body.Equal(payload(types.StringValue("original")))
				if guard.HasError() == complete {
					t.Fatalf("family %s: incomplete credential removal accepted or complete replacement rejected: %v", family, guard)
				}
			}
		}
	}
}

func TestParseTargetImportIDDisambiguation(t *testing.T) {
	const ws = "67dc591a-9bdf-4460-ac93-ab6e3c1ae250"
	const id = "11111111-1111-4111-8111-111111111111"
	cases := []struct {
		raw        string
		wantWS     string
		wantFamily string
		wantID     string
		wantOK     bool
	}{
		{id, "", "", id, true},
		{"openai/" + id, "", "openai", id, true},
		{"adapter/" + id, "", "adapter", id, true},
		{ws + "/" + id, ws, "", id, true},
		{ws + "/openai/" + id, ws, "openai", id, true},
		{ws + "/streaming/" + id, ws, "streaming", id, true},
		{"", "", "", "", false},
		{"/id", "", "", "", false},
		{"openai/", "", "", "", false},
		{ws + "/notafamily/" + id, "", "", "", false},
		{"bad ws/" + id, "", "", "", false},
		{"a/b/c/d", "", "", "", false},
	}
	for _, tc := range cases {
		gotWS, gotFamily, gotID, gotOK := parseTargetImportID(tc.raw)
		if gotOK != tc.wantOK || gotWS != tc.wantWS || gotFamily != tc.wantFamily || gotID != tc.wantID {
			t.Errorf("parseTargetImportID(%q) = (%q,%q,%q,%v), want (%q,%q,%q,%v)",
				tc.raw, gotWS, gotFamily, gotID, gotOK, tc.wantWS, tc.wantFamily, tc.wantID, tc.wantOK)
		}
	}
}

func TestSafeRedTeamErrorTranslatesWorkspaceScopeErrors(t *testing.T) {
	for _, tc := range []struct {
		code   string
		status int
	}{
		{redteam.WorkspaceScopeCodeMissingHeader, http.StatusForbidden},
		{redteam.WorkspaceScopeCodeMissingAccess, http.StatusForbidden},
		{redteam.WorkspaceScopeCodeInvalidHeader, http.StatusBadRequest},
	} {
		err := &redteam.WorkspaceScopeError{
			StatusCode: tc.status,
			Code:       tc.code,
			Message:    "secret-upstream-detail",
			Err:        aisec.NewHTTPError("secret-upstream-detail", aisec.ClientSideError, tc.status),
		}
		got := safeRedTeamError(err, "target")
		if !strings.Contains(got, tc.code) {
			t.Errorf("expected diagnostic for %s to include code, got %q", tc.code, got)
		}
		if strings.Contains(got, "secret-upstream-detail") {
			t.Errorf("diagnostic leaked raw message: %q", got)
		}
	}
}
