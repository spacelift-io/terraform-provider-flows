package provider

import (
	"fmt"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

func TestAppInstallationResource(t *testing.T) {
	name := testName("install")
	renamed := testName("install")

	testCase(t,
		resource.TestStep{
			Config: testAppInstallationConfig(name, "pinned", `"\"first\""`, "#ff0000"),
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttrSet("flows_app_installation.test", "id"),
				resource.TestCheckResourceAttr("flows_app_installation.test", "project_id", testProjectID()),
				resource.TestCheckResourceAttr("flows_app_installation.test", "name", name),
				resource.TestCheckResourceAttrPair("flows_app_installation.test", "app.version_id", "data.flows_app_version.pinned", "id"),
				resource.TestCheckResourceAttr("flows_app_installation.test", "app.custom", "false"),
				resource.TestCheckResourceAttr("flows_app_installation.test", "config_fields.example", `"first"`),
				resource.TestCheckResourceAttr("flows_app_installation.test", "style_override.color", "#ff0000"),
				resource.TestCheckResourceAttr("flows_app_installation.test", "confirm", "true"),
				resource.TestCheckResourceAttr("flows_app_installation.test", "wait_for_ready", "true"),
			),
		},
		resource.TestStep{
			Config: testAppInstallationConfig(renamed, "latest", `"\"second\""`, "#00ff00"),
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction("flows_app_installation.test", plancheck.ResourceActionUpdate),
				},
			},
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr("flows_app_installation.test", "name", renamed),
				resource.TestCheckResourceAttrPair("flows_app_installation.test", "app.version_id", "data.flows_app_version.latest", "id"),
				resource.TestCheckResourceAttr("flows_app_installation.test", "config_fields.example", `"second"`),
				resource.TestCheckResourceAttr("flows_app_installation.test", "style_override.color", "#00ff00"),
			),
		},
		resource.TestStep{
			ResourceName:            "flows_app_installation.test",
			ImportState:             true,
			ImportStateVerify:       true,
			ImportStateVerifyIgnore: []string{"project_id", "config_fields", "confirm", "wait_for_ready"},
		},
		resource.TestStep{
			Config:             testAppInstallationConfig(renamed, "latest", `"\"second\""`, "#00ff00"),
			ResourceName:       "flows_app_installation.test",
			ImportState:        true,
			ImportStateKind:    resource.ImportBlockWithID,
			ExpectNonEmptyPlan: true,
			ImportPlanChecks: resource.ImportPlanChecks{
				PreApply: []plancheck.PlanCheck{
					// Import does not set project_id, so the first plan after it replaces the installation.
					plancheck.ExpectResourceAction("flows_app_installation.test", plancheck.ResourceActionReplace),
				},
			},
		},
	)
}

func TestAppInstallationResourceDeletedOutsideTerraform(t *testing.T) {
	name := testName("install")
	var installationID string

	testCase(t,
		resource.TestStep{
			Config: testAppInstallationConfig(name, "latest", `"\"first\""`, "#ff0000"),
			Check:  testStoreID("flows_app_installation.test", &installationID),
		},
		resource.TestStep{
			PreConfig: func() {
				testDeleteAppInstallation(t, installationID)
			},
			Config: testAppInstallationConfig(name, "latest", `"\"first\""`, "#ff0000"),
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction("flows_app_installation.test", plancheck.ResourceActionCreate),
				},
			},
		},
	)
}

func testAppInstallationConfig(name, version, configValue, color string) string {
	return testConfig(fmt.Sprintf(`
data "flows_app_version" "latest" {
  registry = "Core"
  name     = "Utilities"
}

data "flows_app_version" "pinned" {
  registry = "Core"
  name     = "Utilities"
  version  = "0.4.1"
}

resource "flows_app_installation" "test" {
  project_id = %q
  name       = %q

  app = {
    version_id = data.flows_app_version.%s.id
  }

  config_fields = {
    example = %s
  }

  style_override = {
    color = %q
  }
}
`, testProjectID(), name, version, configValue, color))
}

func testDeleteAppInstallation(t *testing.T, id string) {
	t.Helper()

	_, err := CallFlowsAPI[DeleteAppInstallationRequest, struct{}](testProviderData(), deleteAppInstallationPath, DeleteAppInstallationRequest{ID: id})
	if err != nil {
		t.Fatalf("deleting app installation %s: %v", id, err)
	}

	for range 60 {
		_, err := CallFlowsAPI[GetAppInstallationStatusRequest, GetAppInstallationStatusResponse](testProviderData(), getAppInstallationStatusPath, GetAppInstallationStatusRequest{ID: id})
		if err != nil && err.Error() == "not found" {
			return
		}
		time.Sleep(time.Second)
	}
	t.Fatalf("app installation %s still exists a minute after deleting it", id)
}
