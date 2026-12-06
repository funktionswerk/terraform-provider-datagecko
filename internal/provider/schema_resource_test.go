package provider_test

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"

	"github.com/funktionswerk/terraform-provider-datagecko/internal/provider/testutil"
)

// The two kinds of named schema are one resource; each test runs over both.
var schemaKinds = []string{"datagecko_parameter_set", "datagecko_result_schema"}

func namedSchema(kind, label, name, properties string) string {
	return `
resource "` + kind + `" "` + label + `" {
  name   = "` + name + `"
  schema = jsonencode({ type = "object", properties = ` + properties + ` })
}
`
}

func TestAccSchemaResource_createUpdateImport(t *testing.T) {
	for _, kind := range schemaKinds {
		t.Run(kind, func(t *testing.T) {
			fake := testutil.NewFakeAPI()
			defer fake.Close()
			name := kind + ".day"
			var id string
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: protoV6Factories(),
				Steps: []resource.TestStep{
					{
						Config: providerBlock(fake.Server.URL) + namedSchema(kind, "day", "day", `{ limit = { type = "integer" } }`),
						Check: resource.ComposeAggregateTestCheckFunc(
							captureID(name, &id),
							resource.TestCheckResourceAttr(name, "schema", `{"properties":{"limit":{"type":"integer"}},"type":"object"}`),
						),
					},
					{
						// A rename and a new schema are one replace in place: the id is kept.
						Config: providerBlock(fake.Server.URL) + namedSchema(kind, "day", "one_day", `{ limit = { type = "integer" }, region = { type = "string" } }`),
						ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
							plancheck.ExpectResourceAction(name, plancheck.ResourceActionUpdate),
						}},
						Check: resource.ComposeAggregateTestCheckFunc(
							resource.TestCheckResourceAttr(name, "name", "one_day"),
							func(s *terraform.State) error {
								return resource.TestCheckResourceAttr(name, "id", id)(s)
							},
						),
					},
					{
						ResourceName:      name,
						ImportState:       true,
						ImportStateVerify: true,
					},
				},
			})
		})
	}
}

func TestAccSchemaResource_existingNameIsRefusedOnCreate(t *testing.T) {
	for _, kind := range schemaKinds {
		t.Run(kind, func(t *testing.T) {
			fake := testutil.NewFakeAPI()
			defer fake.Close()
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: protoV6Factories(),
				Steps: []resource.TestStep{{
					Config:      providerBlock(fake.Server.URL) + namedSchema(kind, "a", "day", "{}") + namedSchema(kind, "b", "day", "{}"),
					ExpectError: regexp.MustCompile(`declared outside\s+Terraform;\s+import`),
				}},
			})
		})
	}
}

func TestAccSchemaResource_goneOutsideTerraformIsPlannedAgain(t *testing.T) {
	fake := testutil.NewFakeAPI()
	defer fake.Close()
	config := providerBlock(fake.Server.URL) + namedSchema("datagecko_parameter_set", "day", "day", "{}")
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: protoV6Factories(),
		Steps: []resource.TestStep{
			{Config: config},
			{
				PreConfig: func() { fake.DeleteAllSchemas() },
				Config:    config,
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction("datagecko_parameter_set.day", plancheck.ResourceActionCreate),
				}},
			},
		},
	})
}

func TestAccSchemaResource_deleteWhileAnActionUsesItSurfacesTheConflict(t *testing.T) {
	fake := testutil.NewFakeAPI()
	defer fake.Close()
	var id string
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: protoV6Factories(),
		Steps: []resource.TestStep{
			{
				Config: providerBlock(fake.Server.URL) + namedSchema("datagecko_parameter_set", "day", "day", "{}"),
				Check:  captureID("datagecko_parameter_set.day", &id),
			},
			{
				PreConfig:   func() { fake.DeclareAction("rows", id) },
				Config:      providerBlock(fake.Server.URL),
				ExpectError: regexp.MustCompile(`an action uses it`),
			},
			{
				// The action is deleted; the delete then goes through.
				PreConfig: func() { fake.DeleteAllActions() },
				Config:    providerBlock(fake.Server.URL),
			},
		},
	})
}

func TestAccSchemaResource_aReorderedSchemaWrittenAsTextIsSentAgain(t *testing.T) {
	fake := testutil.NewFakeAPI()
	defer fake.Close()
	const name = "datagecko_parameter_set.day"
	written := func(schema string) string {
		return providerBlock(fake.Server.URL) + `
resource "datagecko_parameter_set" "day" {
  name   = "day"
  schema = <<-JSON
    ` + schema + `
  JSON
}
`
	}
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: protoV6Factories(),
		Steps: []resource.TestStep{
			{
				// Written with spaces, read back compact: the step ends with an empty plan.
				Config: written(`{"type": "object", "properties": {"region": {"type": "string"}, "limit": {"type": "integer"}}}`),
			},
			{
				Config: written(`{"type": "object", "properties": {"limit": {"type": "integer"}, "region": {"type": "string"}}}`),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(name, plancheck.ResourceActionUpdate),
				}},
			},
			{
				ResourceName:            name,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"schema"}, // the import reads it compact; the config holds it as written
			},
		},
	})
}
