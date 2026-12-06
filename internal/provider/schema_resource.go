package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = &schemaResource{}
	_ resource.ResourceWithConfigure   = &schemaResource{}
	_ resource.ResourceWithImportState = &schemaResource{}
)

// schemaResource is a named JSON Schema an action names. Parameter sets and
// result schemas are the same resource under two names, as they are in the API.
type schemaResource struct {
	clientHolder
	kind        SchemaKind
	typeSuffix  string // the type name after the provider's: parameter_set
	noun        string // for messages: parameter set
	description string
}

func NewParameterSetResource() resource.Resource {
	return &schemaResource{
		kind: ParameterSets, typeSuffix: "parameter_set", noun: "parameter set",
		description: "A named JSON Schema for a run's parameters. An action names one; the actions of one query panel share it, and the panel's form is generated from it.",
	}
}

func NewResultSchemaResource() resource.Resource {
	return &schemaResource{
		kind: ResultSchemas, typeSuffix: "result_schema", noun: "result schema",
		description: "A named JSON Schema a run's result must satisfy beside its kind's own shape. An action of result kind parameters must name one.",
	}
}

type schemaModel struct {
	ID     types.String         `tfsdk:"id"`
	Name   types.String         `tfsdk:"name"`
	Schema jsontypes.Normalized `tfsdk:"schema"`
}

func (r *schemaResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_" + r.typeSuffix
}

func (r *schemaResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: r.description + " Rules are the API's, refused by name, never adjusted.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				Description:   "The schema's UUID: what an action names, and the import identifier.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Unique among the organization's " + r.noun + "s. A rename keeps the id.",
			},
			"schema": schema.StringAttribute{
				CustomType:  jsontypes.NormalizedType{},
				Required:    true,
				Description: "A JSON Schema (draft 2020-12) object of at most 16 KB, stored exactly as given; references may only point inside it. Property order is kept and is the order of a form's fields. jsonencode() sorts keys, so write the JSON as text (a heredoc or file()) where the order matters.",
			},
		},
	}
}

func (r *schemaResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan schemaModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	found, err := r.client.CreateSchema(ctx, r.kind, plan.Name.ValueString(), rawJSON(plan.Schema))
	if isConflict(err) {
		refuseExisting(&resp.Diagnostics, "Name already taken", fmt.Sprintf("A %s named %q exists", r.noun, plan.Name.ValueString()))
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Error creating "+r.noun, err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, toSchemaModel(found))...)
}

func (r *schemaResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state schemaModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	found, err := r.client.GetSchema(ctx, r.kind, state.ID.ValueString())
	if isNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Error reading "+r.noun, err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, toSchemaModel(found))...)
}

func (r *schemaResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan schemaModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	found, err := r.client.ReplaceSchema(ctx, r.kind, plan.ID.ValueString(), plan.Name.ValueString(), rawJSON(plan.Schema))
	if err != nil {
		resp.Diagnostics.AddError("Error replacing "+r.noun, err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, toSchemaModel(found))...)
}

func (r *schemaResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state schemaModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.DeleteSchema(ctx, r.kind, state.ID.ValueString())
	if isConflict(err) {
		resp.Diagnostics.AddError("The "+r.noun+" is in use", apiMessage(err))
		return
	}
	finishDelete(&resp.Diagnostics, "deleting "+r.noun, err)
}

func (r *schemaResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func toSchemaModel(s *NamedSchema) schemaModel {
	return schemaModel{
		ID:     types.StringValue(s.ID),
		Name:   types.StringValue(s.Name),
		Schema: normalized(s.Schema),
	}
}
