package supplychain

import (
	"context"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestModelSecurityGroupDeprecationAndNewResource(t *testing.T) {
	ctx := context.Background()

	legacy := NewModelSecurityGroupResource()
	var legacyMeta resource.MetadataResponse
	legacy.Metadata(ctx, resource.MetadataRequest{ProviderTypeName: "prisma-airs"}, &legacyMeta)
	if legacyMeta.TypeName != "prisma-airs_supply_chain_security_group" {
		t.Fatalf("legacy type = %q, want prisma-airs_supply_chain_security_group", legacyMeta.TypeName)
	}
	var legacySchema resource.SchemaResponse
	legacy.Schema(ctx, resource.SchemaRequest{}, &legacySchema)
	if legacySchema.Schema.DeprecationMessage == "" {
		t.Fatal("legacy prisma-airs_supply_chain_security_group must set DeprecationMessage")
	}
	if !strings.Contains(legacySchema.Schema.DeprecationMessage, "prisma-airs_supply_chain_model_security_group") || !strings.Contains(legacySchema.Schema.DeprecationMessage, "moved") {
		t.Fatalf("DeprecationMessage should guide users to prisma-airs_supply_chain_model_security_group and moved {}: %q", legacySchema.Schema.DeprecationMessage)
	}
	if _, ok := legacy.(resource.ResourceWithMoveState); ok {
		t.Fatal("legacy prisma-airs_supply_chain_security_group should not implement MoveState")
	}

	modern := NewSupplyChainModelSecurityGroupResource()
	var modernMeta resource.MetadataResponse
	modern.Metadata(ctx, resource.MetadataRequest{ProviderTypeName: "prisma-airs"}, &modernMeta)
	if modernMeta.TypeName != "prisma-airs_supply_chain_model_security_group" {
		t.Fatalf("modern type = %q, want prisma-airs_supply_chain_model_security_group", modernMeta.TypeName)
	}
	var modernSchema resource.SchemaResponse
	modern.Schema(ctx, resource.SchemaRequest{}, &modernSchema)
	if modernSchema.Schema.DeprecationMessage != "" {
		t.Fatalf("modern resource must not be deprecated: %q", modernSchema.Schema.DeprecationMessage)
	}
	if len(modernSchema.Schema.Attributes) != len(legacySchema.Schema.Attributes) {
		t.Fatalf("modern attribute count = %d, legacy = %d", len(modernSchema.Schema.Attributes), len(legacySchema.Schema.Attributes))
	}
	mover, ok := modern.(resource.ResourceWithMoveState)
	if !ok {
		t.Fatal("prisma-airs_supply_chain_model_security_group must implement resource.ResourceWithMoveState")
	}

	movers := mover.MoveState(ctx)
	if len(movers) != 1 || movers[0].SourceSchema == nil || movers[0].StateMover == nil {
		t.Fatalf("expected 1 configured StateMover, got %d", len(movers))
	}

	// Build source v0 state.
	srcState := tfsdk.State{Schema: *movers[0].SourceSchema}
	orig := ModelSecurityGroupResourceModel{
		ID:          types.StringValue("550e8400-e29b-41d4-a716-446655440000"),
		UUID:        types.StringValue("550e8400-e29b-41d4-a716-446655440000"),
		Name:        types.StringValue("prod-models"),
		Description: types.StringValue("HF models"),
		SourceType:  types.StringValue("HUGGING_FACE"),
		State:       types.StringValue("ACTIVE"),
		CreatedAt:   types.StringValue("2026-10-03T00:00:00Z"),
		UpdatedAt:   types.StringValue("2026-10-04T00:00:00Z"),
	}
	if diags := srcState.Set(ctx, orig); diags.HasError() {
		t.Fatal(diags)
	}

	t.Run("lossless move from prisma-airs_supply_chain_security_group", func(t *testing.T) {
		resp := resource.MoveStateResponse{TargetState: tfsdk.State{Schema: modernSchema.Schema}}
		movers[0].StateMover(ctx, resource.MoveStateRequest{
			SourceProviderAddress: "registry.terraform.io/cdot65/prisma-airs",
			SourceTypeName:        "prisma-airs_supply_chain_security_group",
			SourceSchemaVersion:   0,
			SourceState:           &srcState,
		}, &resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("unexpected MoveState error: %v", resp.Diagnostics)
		}
		if len(resp.Diagnostics.Warnings()) != 0 {
			t.Fatalf("unexpected MoveState warnings: %v", resp.Diagnostics.Warnings())
		}
		var moved ModelSecurityGroupResourceModel
		if diags := resp.TargetState.Get(ctx, &moved); diags.HasError() {
			t.Fatal(diags)
		}
		if moved != orig {
			t.Fatalf("moved state mismatch:\ngot:  %+v\nwant: %+v", moved, orig)
		}
	})

	t.Run("ignores non-matching source types, schema versions, and providers", func(t *testing.T) {
		cases := []resource.MoveStateRequest{
			{SourceProviderAddress: "registry.terraform.io/cdot65/prisma-airs", SourceTypeName: "prisma-airs_supply_chain_group", SourceSchemaVersion: 0, SourceState: &srcState},
			{SourceProviderAddress: "registry.terraform.io/cdot65/prisma-airs", SourceTypeName: "prisma-airs_supply_chain_security_group", SourceSchemaVersion: 1, SourceState: &srcState},
			{SourceProviderAddress: "registry.terraform.io/other/other-provider", SourceTypeName: "prisma-airs_supply_chain_security_group", SourceSchemaVersion: 0, SourceState: &srcState},
		}
		for _, req := range cases {
			resp := resource.MoveStateResponse{TargetState: tfsdk.State{Schema: modernSchema.Schema}}
			movers[0].StateMover(ctx, req, &resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("unexpected error for %+v: %v", req.SourceTypeName, resp.Diagnostics)
			}
			if !resp.TargetState.Raw.IsNull() {
				t.Fatalf("expected TargetState to stay unset for non-matching source %s v%d", req.SourceTypeName, req.SourceSchemaVersion)
			}
		}
	})
}
