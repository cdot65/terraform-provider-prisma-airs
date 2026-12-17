package provider_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestIAMAccessPolicyTerraformLifecycle(t *testing.T) {
	var mu sync.Mutex
	policies := map[string]map[string]any{}
	nextID := 0
	creates, deletes := 0, 0

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		send := func(v any) {
			if err := json.NewEncoder(w).Encode(v); err != nil {
				t.Error(err)
			}
		}
		if r.URL.Path == "/token" {
			send(map[string]any{"access_token": "tok", "expires_in": 3600})
			return
		}
		switch {
		case r.URL.Path == "/iam/access_policies" && r.Method == http.MethodPost:
			var b map[string]any
			_ = json.NewDecoder(r.Body).Decode(&b)
			nextID++
			creates++
			id := fmt.Sprintf("policy-%d", nextID)
			rec := map[string]any{
				"id":                     id,
				"principal":              b["principal"],
				"role":                   b["role"],
				"resource":               b["resource"],
				"principal_type":         "service_account",
				"principal_display_name": "CI Service Account",
			}
			policies[id] = rec
			send(rec)
		case r.URL.Path == "/iam/access_policies" && r.Method == http.MethodGet:
			roleFilter := r.URL.Query().Get("role")
			principalFilter := r.URL.Query().Get("principal")
			items := make([]map[string]any, 0, len(policies))
			for _, rec := range policies {
				if roleFilter != "" && rec["role"] != roleFilter {
					continue
				}
				if principalFilter != "" && rec["principal"] != principalFilter {
					continue
				}
				items = append(items, rec)
			}
			send(map[string]any{"count": len(items), "items": items})
		case strings.HasPrefix(r.URL.Path, "/iam/access_policies/"):
			id := strings.TrimPrefix(r.URL.Path, "/iam/access_policies/")
			rec, ok := policies[id]
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				send(map[string]any{"message": "not found"})
				return
			}
			if r.Method == http.MethodDelete {
				delete(policies, id)
				deletes++
				w.WriteHeader(http.StatusNoContent)
				return
			}
			send(rec)
		default:
			t.Errorf("unexpected route %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)

	base := fmt.Sprintf(`provider "prisma-airs" {
  client_id      = "fixture-client"
  client_secret  = "fixture-secret"
  tsg_id         = "123"
  token_endpoint = %q
  iam_endpoint   = %q
}
`, srv.URL+"/token", srv.URL+"/iam")

	step1 := base + `
resource "prisma-airs_iam_access_policy" "apps" {
  principal  = "svc@example.com"
  role       = "superuser"
  scope_name = "tf_apps"
}

data "prisma-airs_iam_access_policies" "apps" {
  role       = prisma-airs_iam_access_policy.apps.role
  principal  = prisma-airs_iam_access_policy.apps.principal
  scope_name = "tf_apps"
}
`
	step2Replace := base + `
resource "prisma-airs_iam_access_policy" "apps" {
  principal  = "svc@example.com"
  role       = "view_only_admin"
  scope_name = "tf_apps"
}
`

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: step1,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("prisma-airs_iam_access_policy.apps", "id", "policy-1"),
					resource.TestCheckResourceAttr("prisma-airs_iam_access_policy.apps", "resource", "prn:123::::tf_apps"),
					resource.TestCheckResourceAttr("prisma-airs_iam_access_policy.apps", "principal_type", "service_account"),
					resource.TestCheckResourceAttr("data.prisma-airs_iam_access_policies.apps", "total_count", "1"),
				),
			},
			{
				Config:   step1,
				PlanOnly: true,
			},
			{
				ResourceName:      "prisma-airs_iam_access_policy.apps",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: step2Replace,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("prisma-airs_iam_access_policy.apps", "id", "policy-2"),
					resource.TestCheckResourceAttr("prisma-airs_iam_access_policy.apps", "role", "view_only_admin"),
					func(*terraform.State) error {
						mu.Lock()
						defer mu.Unlock()
						if creates != 2 || deletes != 1 {
							return fmt.Errorf("changing role must replace access policy: creates=%d deletes=%d", creates, deletes)
						}
						return nil
					},
				),
			},
		},
		CheckDestroy: func(*terraform.State) error {
			mu.Lock()
			defer mu.Unlock()
			if len(policies) != 0 || deletes != 2 {
				return fmt.Errorf("expected all access policies destroyed: remaining=%d deletes=%d", len(policies), deletes)
			}
			return nil
		},
	})
}
