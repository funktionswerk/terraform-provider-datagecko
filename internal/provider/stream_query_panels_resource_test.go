package provider_test

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"

	"github.com/funktionswerk/terraform-provider-datagecko/internal/provider/testutil"
)

// panelsBase is a stream and the two actions the panels in these tests name.
const panelsBase = sectionsBase + actionBase + `
resource "datagecko_action" "rows" {
  name             = "rows"
  parameter_set_id = datagecko_parameter_set.day.id
  result_kind      = "table"
}

resource "datagecko_action" "totals" {
  name             = "totals"
  parameter_set_id = datagecko_parameter_set.day.id
  result_kind      = "message"
}
`

func TestAccStreamQueryPanelsResource_createUpdateImport(t *testing.T) {
	fake := testutil.NewFakeAPI()
	defer fake.Close()
	const name = "datagecko_stream_query_panels.revenue"
	panels := func(limit string) string {
		return providerBlock(fake.Server.URL) + panelsBase + `
resource "datagecko_stream_query_panels" "revenue" {
  stream_id = datagecko_stream.revenue.id
  panel {
    title = "Top rows"
    actions = [
      { action_id = datagecko_action.rows.id, label = "Rows" },
      { action_id = datagecko_action.totals.id, label = "Totals" },
    ]
    prefill_action_id = datagecko_action.totals.id
    parameters        = jsonencode({ limit = ` + limit + ` })
  }
  panel {
    title   = "Totals"
    actions = [{ action_id = datagecko_action.totals.id, label = "Run" }]
  }
}
`
	}
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: protoV6Factories(),
		Steps: []resource.TestStep{
			{
				Config: panels("10"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "panel.#", "2"),
					resource.TestCheckResourceAttr(name, "panel.0.actions.#", "2"),
					resource.TestCheckResourceAttr(name, "panel.0.actions.1.label", "Totals"),
					resource.TestCheckResourceAttrPair(name, "panel.0.actions.0.action_id", "datagecko_action.rows", "id"),
					resource.TestCheckResourceAttrPair(name, "panel.0.prefill_action_id", "datagecko_action.totals", "id"),
					resource.TestCheckNoResourceAttr(name, "panel.1.prefill_action_id"),
					resource.TestCheckResourceAttr(name, "panel.0.parameters", `{"limit":10}`),
					resource.TestCheckResourceAttr(name, "panel.1.parameters", "{}"),
				),
			},
			{
				Config: panels("25"),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(name, plancheck.ResourceActionUpdate),
				}},
				Check: resource.TestCheckResourceAttr(name, "panel.0.parameters", `{"limit":25}`),
			},
			{
				ResourceName:      name,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: attrImportID(name, "stream_id"),
			},
		},
	})
}

func TestAccStreamQueryPanelsResource_dtIsTheServersError(t *testing.T) {
	fake := testutil.NewFakeAPI()
	defer fake.Close()
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: protoV6Factories(),
		Steps: []resource.TestStep{{
			Config: providerBlock(fake.Server.URL) + panelsBase + `
resource "datagecko_stream_query_panels" "revenue" {
  stream_id = datagecko_stream.revenue.id
  panel {
    title      = "Day"
    actions    = [{ action_id = datagecko_action.rows.id, label = "Run" }]
    parameters = jsonencode({ dt = "2026-01-01" })
  }
}
`,
			ExpectError: regexp.MustCompile(`may not carry\s+dt`),
		}},
	})
}

func TestAccStreamQueryPanelsResource_existingListIsRefusedOnCreate(t *testing.T) {
	fake := testutil.NewFakeAPI()
	defer fake.Close()
	var streamID string
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: protoV6Factories(),
		Steps: []resource.TestStep{
			{
				Config: providerBlock(fake.Server.URL) + panelsBase,
				Check:  captureID("datagecko_stream.revenue", &streamID),
			},
			{
				PreConfig: func() {
					fake.DeclarePanels(streamID, []map[string]interface{}{
						{"title": "Made elsewhere", "actions": []interface{}{map[string]interface{}{"action_id": "a", "label": "Run"}}, "parameters": map[string]interface{}{}},
					})
				},
				Config: providerBlock(fake.Server.URL) + panelsBase + `
resource "datagecko_stream_query_panels" "revenue" {
  stream_id = datagecko_stream.revenue.id
  panel {
    title   = "Totals"
    actions = [{ action_id = datagecko_action.totals.id, label = "Run" }]
  }
}
`,
				ExpectError: regexp.MustCompile(`declared outside\s+Terraform;\s+import`),
			},
		},
	})
}

func TestAccStreamQueryPanelsResource_anUnknownActionIsTheServersError(t *testing.T) {
	fake := testutil.NewFakeAPI()
	defer fake.Close()
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: protoV6Factories(),
		Steps: []resource.TestStep{{
			Config: providerBlock(fake.Server.URL) + sectionsBase + `
resource "datagecko_stream_query_panels" "revenue" {
  stream_id = datagecko_stream.revenue.id
  panel {
    title   = "Day"
    actions = [{ action_id = "not-an-action", label = "Run" }]
  }
}
`,
			ExpectError: regexp.MustCompile(`no such action`),
		}},
	})
}
