package provider

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const testFlowDefinition = `
blocks:
  - name: Endpoint
    type:
      coreBlock: httpEndpoint
    position: [0, 0]
    config:
      path: /hello
      audience: world
      methods:
        - GET
`

const testFlowDefinitionWithSleep = `
blocks:
  - name: Endpoint
    type:
      coreBlock: httpEndpoint
    position: [0, 0]
    config:
      path: /hello
      audience: world
      methods:
        - GET
    inputs:
      default:
        links:
          - block: Sleep
            output: default
        config:
          statusCode: 200
  - name: Sleep
    type:
      coreBlock: sleep
    position: [0, 200]
    inputs:
      default:
        links:
          - block: Endpoint
            output: requests
        config:
          sleep: 1
`

const testFlowDefinitionWithSleepReordered = `
blocks:
  - name: Sleep
    position: [0, 200]
    type: {coreBlock: sleep}
    inputs:
      default:
        config: {sleep: 1}
        links: [{block: Endpoint, output: requests}]
  - name: Endpoint
    position: [0, 0]
    type: {coreBlock: httpEndpoint}
    config: {audience: world, methods: [GET], path: /hello}
    inputs:
      default:
        config: {statusCode: 200}
        links: [{block: Sleep, output: default}]
`

func TestFlowResource(t *testing.T) {
	name := testName("flow")
	renamed := testName("flow")

	testCase(t,
		resource.TestStep{
			Config: testFlowConfig(name, testFlowDefinition, ""),
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttrSet("flows_flow.test", "id"),
				resource.TestCheckResourceAttr("flows_flow.test", "project_id", testProjectID()),
				resource.TestCheckResourceAttr("flows_flow.test", "name", name),
				resource.TestCheckResourceAttr("flows_flow.test", "enabled", "true"),
				resource.TestCheckNoResourceAttr("flows_flow.test", "event_limit"),
				resource.TestCheckResourceAttr("flows_flow.test", "blocks.%", "1"),
				resource.TestCheckResourceAttrSet("flows_flow.test", "blocks.Endpoint.id"),
				resource.TestCheckResourceAttrSet("flows_flow.test", "endpoint_url"),
			),
		},
		resource.TestStep{
			Config: testFlowConfig(renamed, testFlowDefinitionWithSleep, `
  enabled     = false
  event_limit = 1000
`),
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction("flows_flow.test", plancheck.ResourceActionUpdate),
				},
			},
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr("flows_flow.test", "name", renamed),
				resource.TestCheckResourceAttr("flows_flow.test", "enabled", "false"),
				resource.TestCheckResourceAttr("flows_flow.test", "event_limit", "1000"),
				resource.TestCheckResourceAttr("flows_flow.test", "blocks.%", "2"),
				resource.TestCheckResourceAttrSet("flows_flow.test", "blocks.Sleep.id"),
			),
		},
		resource.TestStep{
			Config: testFlowConfig(renamed, testFlowDefinitionWithSleepReordered, `
  enabled     = false
  event_limit = 1000
`),
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PreApply: []plancheck.PlanCheck{
					plancheck.ExpectEmptyPlan(),
				},
			},
		},
		resource.TestStep{
			Config: testFlowConfig(renamed, testFlowDefinitionWithSleep, ""),
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr("flows_flow.test", "enabled", "true"),
				resource.TestCheckNoResourceAttr("flows_flow.test", "event_limit"),
			),
		},
		resource.TestStep{
			ResourceName:            "flows_flow.test",
			ImportState:             true,
			ImportStateVerify:       true,
			ImportStateVerifyIgnore: []string{"definition", "project_id"},
		},
	)
}

func TestFlowResourceImportPlansNothing(t *testing.T) {
	t.Skip("FLO-293 import leaves project_id unset")

	name := testName("flow")

	testCase(t,
		resource.TestStep{
			Config: testFlowConfig(name, testFlowDefinition, ""),
		},
		resource.TestStep{
			Config:          testFlowConfig(name, testFlowDefinition, ""),
			ResourceName:    "flows_flow.test",
			ImportState:     true,
			ImportStateKind: resource.ImportBlockWithID,
		},
	)
}

func TestFlowResourceRejectsEndpointWithoutAudience(t *testing.T) {
	t.Skip("FLO-297 a missing audience fails with a database error")

	definition := `
blocks:
  - name: Endpoint
    type:
      coreBlock: httpEndpoint
    position: [0, 0]
    config:
      path: /hello
      methods:
        - GET
`

	testCase(t, resource.TestStep{
		Config:      testFlowConfig(testName("flow"), definition, ""),
		ExpectError: regexp.MustCompile(`audience`),
	})
}

func TestFlowResourceDeletedOutsideTerraform(t *testing.T) {
	name := testName("flow")
	var flowID string

	testCase(t,
		resource.TestStep{
			Config: testFlowConfig(name, testFlowDefinition, ""),
			Check:  testStoreID("flows_flow.test", &flowID),
		},
		resource.TestStep{
			PreConfig: func() {
				testDeleteFlow(t, flowID)
			},
			Config: testFlowConfig(name, testFlowDefinition, ""),
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction("flows_flow.test", plancheck.ResourceActionCreate),
				},
			},
		},
	)
}

func testFlowConfig(name, definition, extra string) string {
	return testConfig(fmt.Sprintf(`
resource "flows_flow" "test" {
  project_id = %q
  name       = %q
  definition = <<-EOT
%s
EOT
%s
}
`, testProjectID(), name, definition, extra))
}

func testDeleteFlow(t *testing.T, id string) {
	t.Helper()

	_, err := CallFlowsAPI[DeleteFlowRequest, struct{}](testProviderData(), "/provider/flows/delete", DeleteFlowRequest{ID: id})
	if err != nil {
		t.Fatalf("deleting flow %s: %v", id, err)
	}
}

func testStoreID(address string, id *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[address]
		if !ok {
			return fmt.Errorf("%s not found in state", address)
		}
		*id = rs.Primary.ID
		return nil
	}
}
