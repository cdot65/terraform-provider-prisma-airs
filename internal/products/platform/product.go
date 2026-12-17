package platform

import (
	"errors"
	"fmt"

	"github.com/cdot65/prisma-airs-go/aisec"
	gw "github.com/cdot65/prisma-airs-go/aisec/gateway"
	"github.com/cdot65/prisma-airs-go/aisec/iam"
	"github.com/cdot65/prisma-airs-provider/internal/product"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// Client bundles the parent-level AIRS Workspace Service and canonical SCM IAM clients.
type Client struct {
	IAM        *iam.Client
	Workspaces *gw.WorkspaceServiceClient
	TSGID      string
}

// Definition registers top-level Platform & Workspaces resources and data sources.
func Definition() product.Definition {
	return product.Definition{
		ID:          "platform",
		Label:       "Platform & Workspaces",
		Implemented: true,
		TopLevel:    true,
		Configure: func(c product.Credentials, _ map[string]string) (any, error) {
			iamClient, err := iam.NewClient(iam.Opts{
				ClientID:                c.ClientID,
				ClientSecret:            c.ClientSecret,
				TsgID:                   c.TsgID,
				Endpoint:                c.IAMEndpoint,
				TokenEndpoint:           c.TokenEndpoint,
				WithoutResponseDefaults: true,
			})
			if err != nil {
				return nil, err
			}
			// Supply default Gateway data/admin URLs explicitly so platform setup
			// never fails on unrelated PANW_AI_GW_* environment overrides.
			gwClient, err := gw.NewClient(gw.Opts{
				ClientID:                 c.ClientID,
				ClientSecret:             c.ClientSecret,
				TsgID:                    c.TsgID,
				TokenEndpoint:            c.TokenEndpoint,
				DataEndpoint:             aisec.DefaultGatewayDataEndpoint,
				AdminEndpoint:            aisec.DefaultGatewayAdminEndpoint,
				IAMEndpoint:              c.IAMEndpoint,
				WorkspaceServiceEndpoint: c.WorkspaceServiceEndpoint,
				WithoutResponseDefaults:  true,
			})
			if err != nil {
				return nil, err
			}
			return &Client{
				IAM:        iamClient,
				Workspaces: gwClient.WorkspaceService,
				TSGID:      c.TsgID,
			}, nil
		},
		Resources: []product.Resource{
			{New: func() resource.Resource { return &workspaceResource{} }, Guide: "resources/workspace"},
			{New: func() resource.Resource { return &iamAccessPolicyResource{} }, Guide: "resources/iam-access-policy"},
		},
		DataSources: []product.DataSource{
			{New: func() datasource.DataSource { return &workspaceDataSource{} }, Guide: "data-sources/workspace"},
			{New: func() datasource.DataSource { return &workspacesDataSource{} }, Guide: "data-sources/workspaces"},
			{New: func() datasource.DataSource { return &iamAccessPoliciesDataSource{} }, Guide: "data-sources/iam-access-policies"},
		},
	}
}

func platformError(err error) string {
	var sdkErr *aisec.AISecSDKError
	if errors.As(err, &sdkErr) {
		if sdkErr.StatusCode > 0 {
			return fmt.Sprintf("Platform request failed (HTTP %d). Check OAuth2 credentials, IAM permissions, and workspace settings.", sdkErr.StatusCode)
		}
		return "Platform request failed before receiving an HTTP response. Check endpoint configuration and input constraints."
	}
	return "Platform request or response validation failed. Raw response bodies are omitted to avoid exposing credentials."
}
