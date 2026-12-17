package redteam

import (
	"errors"
	"fmt"

	"github.com/cdot65/prisma-airs-go/aisec"
	"github.com/cdot65/prisma-airs-go/aisec/redteam"
	"github.com/cdot65/prisma-airs-provider/internal/product"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func Definition() product.Definition {
	return product.Definition{
		ID: "red_team", Label: "AI Red Teaming", Implemented: true,
		Endpoints: []product.Endpoint{
			{Name: "data_endpoint", Environment: "PANW_RED_TEAM_DATA_ENDPOINT", Description: "Red Teaming data endpoint override."},
			{Name: "mgmt_endpoint", Environment: "PANW_RED_TEAM_MGMT_ENDPOINT", Description: "Red Teaming management endpoint override."},
		},
		Resources: []product.Resource{
			{New: NewAdapterResource, Guide: "resources/red-team-adapter"},
			{New: NewRedTeamTargetResource, Guide: "resources/red-team-target"},
			{New: NewRedTeamCustomPromptSetResource, Guide: "resources/red-team-custom-prompt-set"},
		},
		DataSources: []product.DataSource{{New: NewAdapterDataSource, Guide: "data-sources/red-team-adapter"}, {New: NewAdaptersDataSource, Guide: "data-sources/red-team-adapters"}},
		Configure: func(c product.Credentials, endpoints map[string]string) (any, error) {
			return redteam.NewClient(redteam.Opts{
				ClientID:                c.ClientID,
				ClientSecret:            c.ClientSecret,
				TsgID:                   c.TsgID,
				TokenEndpoint:           c.TokenEndpoint,
				DataEndpoint:            endpoints["data_endpoint"],
				MgmtEndpoint:            endpoints["mgmt_endpoint"],
				WithoutResponseDefaults: true,
			})
		},
	}
}

func getRedTeamClient(data any) (*redteam.Client, diag.Diagnostics) {
	return product.Client[*redteam.Client](data, "red_team", "AI Red Teaming")
}

func redTeamWorkspaceClient(base *redteam.Client, ws types.String) *redteam.Client {
	if !ws.IsNull() && !ws.IsUnknown() && ws.ValueString() != "" {
		return base.WithWorkspace(ws.ValueString())
	}
	return base.WithoutWorkspace()
}

func safeRedTeamError(err error, subject string) string {
	if wsErr, ok := redteam.WorkspaceScopeErrorFrom(err); ok {
		switch wsErr.Code {
		case redteam.WorkspaceScopeCodeMissingHeader:
			return fmt.Sprintf("Red Team %s request requires workspace_id (HTTP %d, %s). Configure workspace_id on this resource or data source.", subject, wsErr.StatusCode, wsErr.Code)
		case redteam.WorkspaceScopeCodeMissingAccess:
			return fmt.Sprintf("Red Team caller lacks access to the configured workspace_id (HTTP %d, %s). Verify IAM scope bindings and access policies.", wsErr.StatusCode, wsErr.Code)
		case redteam.WorkspaceScopeCodeInvalidHeader:
			return fmt.Sprintf("Red Team rejected workspace_id as invalid (HTTP %d, %s). Provide a valid AIRS workspace ID.", wsErr.StatusCode, wsErr.Code)
		default:
			return fmt.Sprintf("Red Team %s workspace scope error (HTTP %d, %s). Verify workspace_id and IAM access policies.", subject, wsErr.StatusCode, wsErr.Code)
		}
	}
	var sdk *aisec.AISecSDKError
	if errors.As(err, &sdk) {
		return fmt.Sprintf("AIRS %s request failed (HTTP %d, %s). Check endpoint, workspace_id, authentication and tenant permissions.", subject, sdk.StatusCode, sdk.ErrorType.String())
	}
	return fmt.Sprintf("AIRS %s request failed. Check endpoint, workspace_id, authentication and tenant permissions.", subject)
}
