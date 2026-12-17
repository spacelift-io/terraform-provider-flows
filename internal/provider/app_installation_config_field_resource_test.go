package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

func TestAppInstallationConfigFieldResource(t *testing.T) {
	t.Skip("FLO-296 destroying the field starts a sync and the installation delete then fails")

	name := testName("install")
	var installationID string

	testCase(t,
		resource.TestStep{
			Config: testAppInstallationConfigFieldConfig(name, `"\"first\""`),
			Check: resource.ComposeTestCheckFunc(
				testStoreID("flows_app_installation.test", &installationID),
				resource.TestCheckResourceAttrPair("flows_app_installation_config_field.test", "app_installation_id", "flows_app_installation.test", "id"),
				resource.TestCheckResourceAttr("flows_app_installation_config_field.test", "key", "extra"),
				resource.TestCheckResourceAttr("flows_app_installation_config_field.test", "value", `"first"`),
			),
		},
		resource.TestStep{
			Config: testAppInstallationConfigFieldConfig(name, `"\"second\""`),
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction("flows_app_installation_config_field.test", plancheck.ResourceActionUpdate),
					plancheck.ExpectResourceAction("flows_app_installation.test", plancheck.ResourceActionNoop),
				},
			},
			Check: resource.TestCheckResourceAttr("flows_app_installation_config_field.test", "value", `"second"`),
		},
		resource.TestStep{
			PreConfig: func() {
				_, err := CallFlowsAPI[UpdateAppInstallationConfigRequest, UpdateAppInstallationConfigResponse](testProviderData(), updateAppInstallationConfigPath, UpdateAppInstallationConfigRequest{
					ID:           installationID,
					ConfigFields: map[string]*string{"extra": nil},
				})
				if err != nil {
					t.Fatalf("removing config field from app installation %s: %v", installationID, err)
				}
			},
			Config: testAppInstallationConfigFieldConfig(name, `"\"second\""`),
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction("flows_app_installation_config_field.test", plancheck.ResourceActionUpdate),
				},
			},
			Check: resource.TestCheckResourceAttr("flows_app_installation_config_field.test", "value", `"second"`),
		},
	)
}

func testAppInstallationConfigFieldConfig(name, value string) string {
	return testConfig(fmt.Sprintf(`
data "flows_app_version" "latest" {
  registry = "Core"
  name     = "Utilities"
}

resource "flows_app_installation" "test" {
  project_id = %q
  name       = %q

  app = {
    version_id = data.flows_app_version.latest.id
  }
}

resource "flows_app_installation_config_field" "test" {
  app_installation_id = flows_app_installation.test.id
  key                 = "extra"
  value               = %s
}
`, testProjectID(), name, value))
}
