package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

func TestSecretResource(t *testing.T) {
	key := testSecretKey()
	renamedKey := testSecretKey()

	testCase(t,
		resource.TestStep{
			Config: testSecretConfig(key, "first"),
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr("flows_secret.test", "id", testProjectID()+"/"+key),
				resource.TestCheckResourceAttr("flows_secret.test", "project_id", testProjectID()),
				resource.TestCheckResourceAttr("flows_secret.test", "key", key),
				resource.TestCheckResourceAttrSet("flows_secret.test", "updated_at"),
				resource.TestCheckNoResourceAttr("flows_secret.test", "value"),
			),
		},
		resource.TestStep{
			ResourceName:      "flows_secret.test",
			ImportState:       true,
			ImportStateId:     testProjectID() + "/" + key,
			ImportStateVerify: true,
		},
		resource.TestStep{
			Config: testSecretConfig(renamedKey, "first"),
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction("flows_secret.test", plancheck.ResourceActionReplace),
				},
			},
			Check: resource.TestCheckResourceAttr("flows_secret.test", "key", renamedKey),
		},
	)
}

func TestSecretResourceDeletedOutsideTerraform(t *testing.T) {
	key := testSecretKey()

	testCase(t,
		resource.TestStep{
			Config: testSecretConfig(key, "value"),
		},
		resource.TestStep{
			PreConfig: func() {
				_, err := CallFlowsAPI[DeleteSecretRequest, struct{}](testProviderData(), "/provider/organization/delete_secret", DeleteSecretRequest{
					ProjectID: testProjectID(),
					Key:       key,
				})
				if err != nil {
					t.Fatalf("deleting secret: %v", err)
				}
			},
			Config: testSecretConfig(key, "value"),
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction("flows_secret.test", plancheck.ResourceActionCreate),
				},
			},
		},
	)
}

// Shows the current bug where a new value alone plans nothing and is never sent.
func TestSecretResourceValueChangeIsNotPlanned(t *testing.T) {
	key := testSecretKey()

	testCase(t,
		resource.TestStep{
			Config: testSecretConfig(key, "first"),
		},
		resource.TestStep{
			Config: testSecretConfig(key, "second"),
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PreApply: []plancheck.PlanCheck{
					plancheck.ExpectEmptyPlan(),
				},
			},
		},
	)
}

func testSecretKey() string {
	return "TF_TEST_" + acctest.RandStringFromCharSet(12, acctest.CharSetAlphaNum)
}

func testSecretConfig(key, value string) string {
	return testConfig(fmt.Sprintf(`
resource "flows_secret" "test" {
  project_id = %q
  key        = %q
  value      = %q
}
`, testProjectID(), key, value))
}
