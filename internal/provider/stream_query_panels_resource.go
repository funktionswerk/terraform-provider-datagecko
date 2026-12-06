package provider

import (
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type panelActionModel struct {
	ActionID types.String `tfsdk:"action_id"`
	Label    types.String `tfsdk:"label"`
}

type panelModel struct {
	Title           types.String         `tfsdk:"title"`
	Actions         []panelActionModel   `tfsdk:"actions"`
	PrefillActionID types.String         `tfsdk:"prefill_action_id"`
	Parameters      jsontypes.Normalized `tfsdk:"parameters"`
}

var panelsShape = listShape[QueryPanel, panelModel]{
	name:        "query_panels",
	singular:    "panel",
	description: "A stream's query panels, in order, replaced whole. A panel is a set of buttons, each a declared action, with fixed parameters; it is a pointer, never a pre-authorization.",
	block: schema.ListNestedBlock{
		Description: "One panel; at most 8 per stream.",
		NestedObject: schema.NestedBlockObject{
			Attributes: map[string]schema.Attribute{
				"title": schema.StringAttribute{Required: true},
				"actions": schema.ListNestedAttribute{
					Required:    true,
					Description: "The panel's buttons, in order; at least one. Their actions share one parameter set.",
					NestedObject: schema.NestedAttributeObject{
						Attributes: map[string]schema.Attribute{
							"action_id": schema.StringAttribute{Required: true, Description: "A declared action's id."},
							"label":     schema.StringAttribute{Required: true, Description: "The button text, unique within the panel."},
						},
					},
				},
				"prefill_action_id": schema.StringAttribute{
					Optional:    true,
					Description: "The id of an action run once when the panel is opened, to fill its form.",
				},
				"parameters": jsonAttribute("Fixed parameters, at most 8 KB; never dt, which datagecko fills."),
			},
		},
	},
	get:     (*Client).GetQueryPanels,
	replace: (*Client).ReplaceQueryPanels,
	toWire: func(models []panelModel) []QueryPanel {
		panels := make([]QueryPanel, len(models))
		for i, p := range models {
			actions := make([]PanelAction, len(p.Actions))
			for j, a := range p.Actions {
				actions[j] = PanelAction{ActionID: a.ActionID.ValueString(), Label: a.Label.ValueString()}
			}
			panels[i] = QueryPanel{
				Title:           p.Title.ValueString(),
				Actions:         actions,
				PrefillActionID: p.PrefillActionID.ValueStringPointer(),
				Parameters:      rawJSON(p.Parameters),
			}
		}
		return panels
	},
	toModel: func(panels []QueryPanel) []panelModel {
		models := make([]panelModel, len(panels))
		for i, p := range panels {
			actions := make([]panelActionModel, len(p.Actions))
			for j, a := range p.Actions {
				actions[j] = panelActionModel{ActionID: types.StringValue(a.ActionID), Label: types.StringValue(a.Label)}
			}
			models[i] = panelModel{
				Title:           types.StringValue(p.Title),
				Actions:         actions,
				PrefillActionID: types.StringPointerValue(p.PrefillActionID),
				Parameters:      normalized(p.Parameters),
			}
		}
		return models
	},
}

func NewStreamQueryPanelsResource() resource.Resource {
	return newListResource(panelsShape)
}
