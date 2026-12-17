package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestProjectDataSource(t *testing.T) {
	testCase(t, resource.TestStep{
		Config: testConfig(fmt.Sprintf(`
data "flows_project" "test" {
  id = %q
}
`, testProjectID())),
		Check: resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr("data.flows_project.test", "id", testProjectID()),
			resource.TestCheckResourceAttrSet("data.flows_project.test", "name"),
		),
	})
}
