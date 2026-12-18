package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

func TestDataTableColumnResource(t *testing.T) {
	table := testName("table")
	refTable := testName("table")

	testCase(t,
		resource.TestStep{
			Config: testDataTableColumnConfig(table, refTable, "status", `type = "string"`),
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttrSet("flows_data_table_column.test", "id"),
				resource.TestCheckResourceAttrPair("flows_data_table_column.test", "data_table_id", "flows_data_table.test", "id"),
				resource.TestCheckResourceAttr("flows_data_table_column.test", "name", "status"),
				resource.TestCheckResourceAttr("flows_data_table_column.test", "type", "string"),
				resource.TestCheckNoResourceAttr("flows_data_table_column.test", "ref_table_id"),
			),
		},
		resource.TestStep{
			Config: testDataTableColumnConfig(table, refTable, "state", `type = "string"`),
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction("flows_data_table_column.test", plancheck.ResourceActionUpdate),
				},
			},
			Check: resource.TestCheckResourceAttr("flows_data_table_column.test", "name", "state"),
		},
		resource.TestStep{
			Config: testDataTableColumnConfig(table, refTable, "state", `
  type         = "row_ref"
  ref_table_id = flows_data_table.ref.id
`),
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction("flows_data_table_column.test", plancheck.ResourceActionReplace),
				},
			},
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr("flows_data_table_column.test", "type", "row_ref"),
				resource.TestCheckResourceAttrPair("flows_data_table_column.test", "ref_table_id", "flows_data_table.ref", "id"),
			),
		},
		resource.TestStep{
			ResourceName:      "flows_data_table_column.test",
			ImportState:       true,
			ImportStateVerify: true,
		},
	)
}

func TestDataTableColumnResourceDeletedOutsideTerraform(t *testing.T) {
	table := testName("table")
	refTable := testName("table")
	var columnID string

	testCase(t,
		resource.TestStep{
			Config: testDataTableColumnConfig(table, refTable, "status", `type = "string"`),
			Check:  testStoreID("flows_data_table_column.test", &columnID),
		},
		resource.TestStep{
			PreConfig: func() {
				_, err := CallFlowsAPI[DeleteDataTableColumnRequest, struct{}](testProviderData(), "/provider/datatables/delete_datatable_column", DeleteDataTableColumnRequest{ID: columnID})
				if err != nil {
					t.Fatalf("deleting data table column %s: %v", columnID, err)
				}
			},
			Config: testDataTableColumnConfig(table, refTable, "status", `type = "string"`),
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction("flows_data_table_column.test", plancheck.ResourceActionCreate),
				},
			},
		},
	)
}

func testDataTableColumnConfig(table, refTable, column, typeConfig string) string {
	return testConfig(fmt.Sprintf(`
resource "flows_data_table" "test" {
  project_id = %[1]q
  name       = %[2]q
}

resource "flows_data_table" "ref" {
  project_id = %[1]q
  name       = %[3]q
}

resource "flows_data_table_column" "test" {
  data_table_id = flows_data_table.test.id
  name          = %[4]q
  %[5]s
}
`, testProjectID(), table, refTable, column, typeConfig))
}
