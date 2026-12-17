package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

func TestAppInstallationRelatedResources(t *testing.T) {
	name := testName("install")
	var installationID string

	testCase(t,
		resource.TestStep{
			Config: testAppInstallationRelatedConfig(name),
			Check: resource.ComposeTestCheckFunc(
				testStoreID("flows_app_installation.test", &installationID),
				resource.TestCheckResourceAttr("flows_app_installation_confirmation.test", "status", "ready"),
				resource.TestCheckResourceAttr("flows_app_installation_confirmation.test", "wait_for_ready", "true"),
				resource.TestCheckResourceAttr("flows_app_installation_wait_for_ready.test", "status", "ready"),
			),
		},
		resource.TestStep{
			PreConfig: func() {
				testDeleteAppInstallation(t, installationID)
			},
			Config: testAppInstallationRelatedConfig(name),
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction("flows_app_installation.test", plancheck.ResourceActionCreate),
					plancheck.ExpectResourceAction("flows_app_installation_confirmation.test", plancheck.ResourceActionCreate),
					plancheck.ExpectResourceAction("flows_app_installation_wait_for_ready.test", plancheck.ResourceActionCreate),
				},
			},
		},
	)
}

func testAppInstallationRelatedConfig(name string) string {
	return testConfig(fmt.Sprintf(`
data "flows_app_version" "latest" {
  registry = "Core"
  name     = "Utilities"
}

resource "flows_app_installation" "test" {
  project_id     = %q
  name           = %q
  confirm        = false
  wait_for_ready = false

  app = {
    version_id = data.flows_app_version.latest.id
  }
}

resource "flows_app_installation_confirmation" "test" {
  app_installation_id = flows_app_installation.test.id
}

resource "flows_app_installation_wait_for_ready" "test" {
  app_installation_id = flows_app_installation.test.id

  depends_on = [flows_app_installation_confirmation.test]
}
`, testProjectID(), name))
}
