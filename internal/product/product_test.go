package product

import "testing"

func TestDefinitionTypePrefix(t *testing.T) {
	scoped := Definition{ID: "gateway"}
	if got := scoped.TypePrefix("prisma-airs"); got != "prisma-airs_gateway_" {
		t.Fatalf("scoped prefix = %q, want prisma-airs_gateway_", got)
	}
	top := Definition{ID: "platform", TopLevel: true}
	if got := top.TypePrefix("prisma-airs"); got != "prisma-airs_" {
		t.Fatalf("top-level prefix = %q, want prisma-airs_", got)
	}
}

func TestCredentialsIncludeParentEndpoints(t *testing.T) {
	c := Credentials{
		ClientID:                 "id",
		ClientSecret:             "secret",
		TsgID:                    "123",
		TokenEndpoint:            "https://auth.example.com",
		WorkspaceServiceEndpoint: "https://ws.example.com",
		IAMEndpoint:              "https://iam.example.com",
	}
	if !c.Complete() {
		t.Fatal("expected complete credentials")
	}
	if c.WorkspaceServiceEndpoint != "https://ws.example.com" || c.IAMEndpoint != "https://iam.example.com" {
		t.Fatal("parent endpoints not retained on Credentials")
	}
}
