package provider

import (
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

var testEnvVars = []string{"FLOWS_ENDPOINT", "FLOWS_TOKEN", "FLOWS_TEST_PROJECT_ID"}

var testProtoV6ProviderFactories = map[string]func() (tfprotov6.ProviderServer, error){
	"flows": providerserver.NewProtocol6WithError(New("test")()),
}

func testCase(t *testing.T, steps ...resource.TestStep) {
	t.Helper()

	resource.ParallelTest(t, resource.TestCase{
		IsUnitTest:               true,
		PreCheck:                 func() { testPreCheck(t) },
		ProtoV6ProviderFactories: testProtoV6ProviderFactories,
		Steps:                    steps,
	})
}

func testPreCheck(t *testing.T) {
	t.Helper()

	for _, name := range testEnvVars {
		if os.Getenv(name) == "" {
			t.Fatalf("%s must be set to run the provider tests", name)
		}
	}
}

func testConfig(config string) string {
	return fmt.Sprintf(`
provider "flows" {
  endpoint = %q
}

%s
`, os.Getenv("FLOWS_ENDPOINT"), config)
}

func testProjectID() string {
	return os.Getenv("FLOWS_TEST_PROJECT_ID")
}

func testName(prefix string) string {
	return fmt.Sprintf("tf-test-%s-%s", prefix, acctest.RandString(8))
}

func testProviderData() FlowsProviderConfiguredData {
	return FlowsProviderConfiguredData{
		Endpoint: os.Getenv("FLOWS_ENDPOINT"),
		Token:    os.Getenv("FLOWS_TOKEN"),
	}
}
