package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

func TestDataTableResource(t *testing.T) {
	name := testName("table")
	renamed := testName("table")

	testCase(t,
		resource.TestStep{
			Config: testDataTableConfig(name),
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttrSet("flows_data_table.test", "id"),
				resource.TestCheckResourceAttr("flows_data_table.test", "project_id", testProjectID()),
				resource.TestCheckResourceAttr("flows_data_table.test", "name", name),
			),
		},
		resource.TestStep{
			Config: testDataTableConfig(renamed),
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction("flows_data_table.test", plancheck.ResourceActionUpdate),
				},
			},
			Check: resource.TestCheckResourceAttr("flows_data_table.test", "name", renamed),
		},
		resource.TestStep{
			ResourceName:            "flows_data_table.test",
			ImportState:             true,
			ImportStateVerify:       true,
			ImportStateVerifyIgnore: []string{"project_id"},
		},
		resource.TestStep{
			Config:             testDataTableConfig(renamed),
			ResourceName:       "flows_data_table.test",
			ImportState:        true,
			ImportStateKind:    resource.ImportBlockWithID,
			ExpectNonEmptyPlan: true,
			ImportPlanChecks: resource.ImportPlanChecks{
				PreApply: []plancheck.PlanCheck{
					// Import does not set project_id, so the first plan after it replaces the table.
					plancheck.ExpectResourceAction("flows_data_table.test", plancheck.ResourceActionReplace),
				},
			},
		},
	)
}

func TestDataTableResourceDeletedOutsideTerraform(t *testing.T) {
	name := testName("table")
	var tableID string

	testCase(t,
		resource.TestStep{
			Config: testDataTableConfig(name),
			Check:  testStoreID("flows_data_table.test", &tableID),
		},
		resource.TestStep{
			PreConfig: func() {
				_, err := CallFlowsAPI[DeleteDataTableRequest, struct{}](testProviderData(), "/provider/datatables/delete", DeleteDataTableRequest{ID: tableID})
				if err != nil {
					t.Fatalf("deleting data table %s: %v", tableID, err)
				}
			},
			Config: testDataTableConfig(name),
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction("flows_data_table.test", plancheck.ResourceActionCreate),
				},
			},
		},
	)
}

func testDataTableConfig(name string) string {
	return testConfig(fmt.Sprintf(`
resource "flows_data_table" "test" {
  project_id = %q
  name       = %q
}
`, testProjectID(), name))
}
