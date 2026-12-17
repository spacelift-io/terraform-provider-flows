package provider

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAppVersionDataSource(t *testing.T) {
	testCase(t,
		resource.TestStep{
			Config: testConfig(`
data "flows_app_version" "latest" {
  name = "Utilities"
}

data "flows_app_version" "pinned" {
  registry = "Core"
  name     = "Utilities"
  version  = "0.1.0"
}
`),
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttrSet("data.flows_app_version.latest", "id"),
				resource.TestCheckResourceAttrSet("data.flows_app_version.pinned", "id"),
				func(s *terraform.State) error {
					latest := s.RootModule().Resources["data.flows_app_version.latest"].Primary.ID
					pinned := s.RootModule().Resources["data.flows_app_version.pinned"].Primary.ID
					if latest == pinned {
						return fmt.Errorf("latest and pinned versions are both %s", latest)
					}
					return nil
				},
			),
		},
		resource.TestStep{
			Config: testConfig(`
data "flows_app_version" "missing" {
  name = "No Such App"
}
`),
			ExpectError: regexp.MustCompile(`app "No Such App" not found`),
		},
	)
}
