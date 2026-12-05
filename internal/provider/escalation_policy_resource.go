package provider

import (
	"context"
	"errors"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.Resource = &EscalationPolicyResource{}
var _ resource.ResourceWithImportState = &EscalationPolicyResource{}

// EscalationPolicyResource defines the resource implementation.
type EscalationPolicyResource struct {
	client *Client
}

// EscalationPolicyResourceModel describes the resource data model.
type EscalationPolicyResourceModel struct {
	ID                       types.String `tfsdk:"id"`
	Name                     types.String `tfsdk:"name"`
	Description              types.String `tfsdk:"description"`
	RepeatCount              types.Int64  `tfsdk:"repeat_count"`
	AckRepageMinutes         types.Int64  `tfsdk:"ack_repage_minutes"`
	MinimumSeverity          types.Int64  `tfsdk:"minimum_severity"`
	RoutingOrder             types.Int64  `tfsdk:"routing_order"`
	SiteIDs                  types.Set    `tfsdk:"site_ids"`
	DeviceRoles              types.Set    `tfsdk:"device_roles"`
	AlertTypes               types.Set    `tfsdk:"alert_types"`
	CheckTypes               types.Set    `tfsdk:"check_types"`
	HandoffNotificationsMode types.String `tfsdk:"handoff_notifications_mode"`
	InsertedAt               types.String `tfsdk:"inserted_at"`
}

// policyFilterSet is a routing filter on an escalation policy. An empty set
// matches everything. Unset keeps the server's current value.
func policyFilterSet(description string) schema.SetAttribute {
	return schema.SetAttribute{
		Description: description + " An empty set matches all. Unset keeps the current value.",
		ElementType: types.StringType,
		Optional:    true,
		Computed:    true,
		PlanModifiers: []planmodifier.Set{
			setplanmodifier.UseStateForUnknown(),
		},
	}
}

// NewEscalationPolicyResource creates a new escalation policy resource.
func NewEscalationPolicyResource() resource.Resource {
	return &EscalationPolicyResource{}
}

func (r *EscalationPolicyResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_escalation_policy"
}

func (r *EscalationPolicyResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a TowerOps escalation policy.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "The unique identifier of the escalation policy.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Description: "The name of the escalation policy.",
				Required:    true,
			},
			"description": schema.StringAttribute{
				Description: "A description of the escalation policy.",
				Optional:    true,
			},
			"repeat_count": schema.Int64Attribute{
				Description: "Number of times to repeat the escalation cycle. The server default is 24.",
				Optional:    true,
				Computed:    true,
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"ack_repage_minutes": schema.Int64Attribute{
				Description: "Minutes after an acknowledgement before the alert pages again. Unset disables re-paging.",
				Optional:    true,
			},
			"minimum_severity": schema.Int64Attribute{
				Description: "Lowest alert severity this policy routes: 1 or 2. Unset routes every severity.",
				Optional:    true,
			},
			"routing_order": schema.Int64Attribute{
				Description: "Evaluation order when several policies match an alert; lower runs first. The server default is 0.",
				Optional:    true,
				Computed:    true,
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"site_ids":     policyFilterSet("Sites whose alerts this policy routes."),
			"device_roles": policyFilterSet("Device roles whose alerts this policy routes."),
			"alert_types":  policyFilterSet("Alert types this policy routes."),
			"check_types":  policyFilterSet("Check types whose alerts this policy routes."),
			"handoff_notifications_mode": schema.StringAttribute{
				Description: "When on-call handoff notifications are sent: when_in_use_by_service, always, or never. The API does not return this value; Terraform retains it in state.",
				Optional:    true,
			},
			"inserted_at": schema.StringAttribute{
				Description: "The timestamp when the escalation policy was created.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func (r *EscalationPolicyResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *Client, got: %T", req.ProviderData),
		)
		return
	}

	r.client = client
}

func (r *EscalationPolicyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data EscalationPolicyResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	policy := buildEscalationPolicyFromModel(ctx, &data, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	created, err := r.client.CreateEscalationPolicy(policy)
	if err != nil {
		resp.Diagnostics.AddError("Failed to create escalation policy", err.Error())
		return
	}

	applyEscalationPolicyToModel(ctx, &data, created, &resp.Diagnostics)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *EscalationPolicyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data EscalationPolicyResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	policy, err := r.client.GetEscalationPolicy(data.ID.ValueString())
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Failed to read escalation policy", err.Error())
		return
	}

	applyEscalationPolicyToModel(ctx, &data, policy, &resp.Diagnostics)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *EscalationPolicyResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data EscalationPolicyResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	policy := buildEscalationPolicyFromModel(ctx, &data, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	updated, err := r.client.UpdateEscalationPolicy(data.ID.ValueString(), policy)
	if errors.Is(err, ErrNotFound) {
		updated, err = r.client.CreateEscalationPolicy(policy)
		if err != nil {
			resp.Diagnostics.AddError("Failed to create escalation policy (after 404 on update)", err.Error())
			return
		}
	} else if err != nil {
		resp.Diagnostics.AddError("Failed to update escalation policy", err.Error())
		return
	}

	applyEscalationPolicyToModel(ctx, &data, updated, &resp.Diagnostics)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *EscalationPolicyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data EscalationPolicyResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.DeleteEscalationPolicy(data.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Failed to delete escalation policy", err.Error())
		return
	}
}

func (r *EscalationPolicyResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// buildEscalationPolicyFromModel converts the Terraform model to the API body.
func buildEscalationPolicyFromModel(ctx context.Context, data *EscalationPolicyResourceModel, diags *diag.Diagnostics) EscalationPolicyAPI {
	return EscalationPolicyAPI{
		Name:                     data.Name.ValueString(),
		Description:              stringPtr(data.Description),
		RepeatCount:              intPtr(data.RepeatCount),
		AckRepageMinutes:         intPtr(data.AckRepageMinutes),
		MinimumSeverity:          intPtr(data.MinimumSeverity),
		RoutingOrder:             intPtr(data.RoutingOrder),
		SiteIDs:                  stringSlicePtr(ctx, data.SiteIDs, diags),
		DeviceRoles:              stringSlicePtr(ctx, data.DeviceRoles, diags),
		AlertTypes:               stringSlicePtr(ctx, data.AlertTypes, diags),
		CheckTypes:               stringSlicePtr(ctx, data.CheckTypes, diags),
		HandoffNotificationsMode: stringPtr(data.HandoffNotificationsMode),
	}
}

// applyEscalationPolicyToModel maps an API response onto the model.
// handoff_notifications_mode is never returned, so it keeps its value.
func applyEscalationPolicyToModel(ctx context.Context, data *EscalationPolicyResourceModel, policy *EscalationPolicyAPI, diags *diag.Diagnostics) {
	data.ID = types.StringValue(policy.ID)
	data.Name = types.StringValue(policy.Name)
	data.InsertedAt = types.StringValue(policy.InsertedAt)
	data.Description = stringValue(policy.Description)
	data.RepeatCount = computedInt(data.RepeatCount, policy.RepeatCount)
	data.AckRepageMinutes = intValue(policy.AckRepageMinutes)
	data.MinimumSeverity = intValue(policy.MinimumSeverity)
	data.RoutingOrder = computedInt(data.RoutingOrder, policy.RoutingOrder)
	data.SiteIDs = stringSetValue(ctx, derefStrings(policy.SiteIDs), diags)
	data.DeviceRoles = stringSetValue(ctx, derefStrings(policy.DeviceRoles), diags)
	data.AlertTypes = stringSetValue(ctx, derefStrings(policy.AlertTypes), diags)
	data.CheckTypes = stringSetValue(ctx, derefStrings(policy.CheckTypes), diags)
}

func derefStrings(p *[]string) []string {
	if p == nil {
		return nil
	}
	return *p
}
