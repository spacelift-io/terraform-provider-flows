package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestDataTableAttachmentResource(t *testing.T) {
	table := testName("table")
	flows := [2]string{testName("flow"), testName("flow")}

	testCase(t,
		resource.TestStep{
			Config: testDataTableAttachmentConfig(table, flows, "first"),
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttrPair("flows_data_table_attachment.test", "data_table_id", "flows_data_table.test", "id"),
				resource.TestCheckResourceAttrPair("flows_data_table_attachment.test", "flow_id", "flows_flow.first", "id"),
				testCheckAttachmentID("flows_data_table_attachment.test", "flows_data_table.test", "flows_flow.first"),
			),
		},
		resource.TestStep{
			Config: testDataTableAttachmentConfig(table, flows, "second"),
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction("flows_data_table_attachment.test", plancheck.ResourceActionReplace),
				},
			},
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttrPair("flows_data_table_attachment.test", "flow_id", "flows_flow.second", "id"),
				testCheckAttachmentID("flows_data_table_attachment.test", "flows_data_table.test", "flows_flow.second"),
			),
		},
	)
}

func TestDataTableAttachmentResourceDetachedOutsideTerraform(t *testing.T) {
	t.Skip("FLO-295 read never checks the attachment so a detach plans nothing")

	table := testName("table")
	flows := [2]string{testName("flow"), testName("flow")}
	var tableID, flowID string

	testCase(t,
		resource.TestStep{
			Config: testDataTableAttachmentConfig(table, flows, "first"),
			Check: resource.ComposeTestCheckFunc(
				testStoreID("flows_data_table.test", &tableID),
				testStoreID("flows_flow.first", &flowID),
			),
		},
		resource.TestStep{
			PreConfig: func() {
				_, err := CallFlowsAPI[DetachDataTableFromFlowRequest, struct{}](testProviderData(), "/provider/datatables/detach_from_flow", DetachDataTableFromFlowRequest{
					DataTableID: tableID,
					FlowID:      flowID,
				})
				if err != nil {
					t.Fatalf("detaching data table %s from flow %s: %v", tableID, flowID, err)
				}
			},
			Config: testDataTableAttachmentConfig(table, flows, "first"),
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction("flows_data_table_attachment.test", plancheck.ResourceActionCreate),
				},
			},
		},
	)
}

func testCheckAttachmentID(address, tableAddress, flowAddress string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		resources := s.RootModule().Resources
		want := resources[tableAddress].Primary.ID + "/" + resources[flowAddress].Primary.ID
		return resource.TestCheckResourceAttr(address, "id", want)(s)
	}
}

func testDataTableAttachmentConfig(table string, flows [2]string, attachedFlow string) string {
	return testConfig(fmt.Sprintf(`
resource "flows_data_table" "test" {
  project_id = %[1]q
  name       = %[2]q
}

resource "flows_flow" "first" {
  project_id = %[1]q
  name       = %[3]q
  definition = <<-EOT
%[5]s
EOT
}

resource "flows_flow" "second" {
  project_id = %[1]q
  name       = %[4]q
  definition = <<-EOT
%[5]s
EOT
}

resource "flows_data_table_attachment" "test" {
  data_table_id = flows_data_table.test.id
  flow_id       = flows_flow.%[6]s.id
}
`, testProjectID(), table, flows[0], flows[1], testFlowDefinition, attachedFlow))
}
