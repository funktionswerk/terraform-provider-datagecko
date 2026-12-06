package provider_test

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"

	"github.com/funktionswerk/terraform-provider-datagecko/internal/provider/testutil"
)

// actionBase is the parameter set every action in these tests names.
const actionBase = `
resource "datagecko_parameter_set" "day" {
  name   = "day"
  schema = jsonencode({ type = "object", properties = { limit = { type = "integer" } } })
}
`

// rowsAction is the smallest action: a name, its parameter set and its result kind.
func rowsAction(label, name string) string {
	return `
resource "datagecko_action" "` + label + `" {
  name             = "` + name + `"
  parameter_set_id = datagecko_parameter_set.day.id
  result_kind      = "table"
}
`
}

func TestAccActionResource_createUpdateImport(t *testing.T) {
	fake := testutil.NewFakeAPI()
	defer fake.Close()
	const name = "datagecko_action.rows"
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: protoV6Factories(),
		Steps: []resource.TestStep{
			{
				Config: providerBlock(fake.Server.URL) + actionBase + `
resource "datagecko_action" "rows" {
  name              = "rows"
  description       = "Top rows of the day"
  parameter_set_id  = datagecko_parameter_set.day.id
  result_kind       = "table"
  expires_after     = 120
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet(name, "id"),
					resource.TestCheckResourceAttr(name, "expires_after", "120"),
					resource.TestCheckResourceAttr(name, "result_max_bytes", "1048576"),
					resource.TestCheckResourceAttr(name, "request_role", "member"),
				),
			},
			{
				// Dropping expires_after keeps the stored value (Optional + Computed);
				// the replace still sends it, from the plan.
				Config: providerBlock(fake.Server.URL) + actionBase + `
resource "datagecko_action" "rows" {
  name              = "rows"
  description       = "Top rows"
  parameter_set_id  = datagecko_parameter_set.day.id
  result_kind       = "message"
}
`,
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(name, plancheck.ResourceActionUpdate),
				}},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "description", "Top rows"),
					resource.TestCheckResourceAttr(name, "result_kind", "message"),
					resource.TestCheckResourceAttr(name, "expires_after", "120"),
				),
			},
			{
				ResourceName:                         name,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateId:                        "rows",
				ImportStateVerifyIdentifierAttribute: "name",
			},
		},
	})
}

func TestAccActionResource_serverDefaultsReadBackWithoutADiff(t *testing.T) {
	fake := testutil.NewFakeAPI()
	defer fake.Close()
	const name = "datagecko_action.rows"
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: protoV6Factories(),
		Steps: []resource.TestStep{{
			Config: providerBlock(fake.Server.URL) + actionBase + rowsAction("rows", "rows"),
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr(name, "expires_after", "10"),
				resource.TestCheckResourceAttr(name, "result_max_bytes", "1048576"),
				resource.TestCheckResourceAttr(name, "request_role", "member"),
				resource.TestCheckResourceAttrPair(name, "parameter_set_id", "datagecko_parameter_set.day", "id"),
				resource.TestCheckNoResourceAttr(name, "result_schema_id"),
				resource.TestCheckResourceAttr(name, "description", ""),
			),
		}},
	})
}

func TestAccActionResource_renameReplaces(t *testing.T) {
	fake := testutil.NewFakeAPI()
	defer fake.Close()
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: protoV6Factories(),
		Steps: []resource.TestStep{
			{Config: providerBlock(fake.Server.URL) + actionBase + rowsAction("rows", "rows")},
			{
				Config: providerBlock(fake.Server.URL) + actionBase + rowsAction("rows", "top_rows"),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction("datagecko_action.rows", plancheck.ResourceActionReplace),
				}},
				Check: resource.TestCheckResourceAttr("datagecko_action.rows", "name", "top_rows"),
			},
		},
	})
}

func TestAccActionResource_overCapIsTheServersError(t *testing.T) {
	fake := testutil.NewFakeAPI()
	defer fake.Close()
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: protoV6Factories(),
		Steps: []resource.TestStep{{
			Config: providerBlock(fake.Server.URL) + actionBase + `
resource "datagecko_action" "slow" {
  name             = "slow"
  parameter_set_id = datagecko_parameter_set.day.id
  result_kind      = "table"
  expires_after    = 7200
}
`,
			ExpectError: regexp.MustCompile("3600"),
		}},
	})
}

func TestAccActionResource_existingNameIsRefusedOnCreate(t *testing.T) {
	fake := testutil.NewFakeAPI()
	defer fake.Close()
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: protoV6Factories(),
		Steps: []resource.TestStep{{
			Config:      providerBlock(fake.Server.URL) + actionBase + rowsAction("a", "rows") + rowsAction("b", "rows"),
			ExpectError: regexp.MustCompile(`declared outside\s+Terraform;\s+import`),
		}},
	})
}

func TestAccActionResource_deleteWhileARunIsInFlightSurfacesTheConflict(t *testing.T) {
	fake := testutil.NewFakeAPI()
	defer fake.Close()
	declared := providerBlock(fake.Server.URL) + actionBase + rowsAction("rows", "rows")
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: protoV6Factories(),
		Steps: []resource.TestStep{
			{Config: declared},
			{
				PreConfig:   func() { fake.SetRunInFlight("rows") },
				Config:      providerBlock(fake.Server.URL),
				ExpectError: regexp.MustCompile(`runs in\s+flight`),
			},
			{
				// The run finishes; the delete then goes through.
				PreConfig: func() { fake.ClearRunsInFlight() },
				Config:    providerBlock(fake.Server.URL),
			},
		},
	})
}

func TestAccActionResource_aParametersResultNeedsAResultSchema(t *testing.T) {
	fake := testutil.NewFakeAPI()
	defer fake.Close()
	const name = "datagecko_action.prefill"
	prefill := func(resultSchema string) string {
		return providerBlock(fake.Server.URL) + actionBase + `
resource "datagecko_result_schema" "day" {
  name   = "day"
  schema = jsonencode({ type = "object", properties = { limit = { type = "integer" } } })
}

resource "datagecko_action" "prefill" {
  name             = "prefill"
  parameter_set_id = datagecko_parameter_set.day.id
  result_kind      = "parameters"` + resultSchema + `
}
`
	}
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: protoV6Factories(),
		Steps: []resource.TestStep{
			{
				Config:      prefill(""),
				ExpectError: regexp.MustCompile(`result_schema_id is required`),
			},
			{
				Config: prefill("\n  result_schema_id = datagecko_result_schema.day.id"),
				Check:  resource.TestCheckResourceAttrPair(name, "result_schema_id", "datagecko_result_schema.day", "id"),
			},
			{
				ResourceName:                         name,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateId:                        "prefill",
				ImportStateVerifyIdentifierAttribute: "name",
			},
		},
	})
}
