package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestDataTableColumnsDataSource(t *testing.T) {
	table := testName("table")
	refTable := testName("table")
	config := testDataTableColumnConfig(table, refTable, "owner", `
  type         = "row_ref"
  ref_table_id = flows_data_table.ref.id
`) + `
resource "flows_data_table_column" "second" {
  data_table_id = flows_data_table.test.id
  name          = "count"
  type          = "integer"
}

data "flows_data_table_columns" "test" {
  data_table_id = flows_data_table.test.id

  depends_on = [flows_data_table_column.test, flows_data_table_column.second]
}
`

	testCase(t, resource.TestStep{
		Config: config,
		Check: resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr("data.flows_data_table_columns.test", "columns.#", "2"),
			resource.TestCheckTypeSetElemNestedAttrs("data.flows_data_table_columns.test", "columns.*", map[string]string{
				"name": "owner",
				"type": "row_ref",
			}),
			resource.TestCheckTypeSetElemAttrPair("data.flows_data_table_columns.test", "columns.*.ref_table_id", "flows_data_table.ref", "id"),
			resource.TestCheckTypeSetElemNestedAttrs("data.flows_data_table_columns.test", "columns.*", map[string]string{
				"name": "count",
				"type": "integer",
			}),
		),
	})
}
