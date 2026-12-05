package provider

import (
	"context"
	"errors"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.Resource = &MaintenanceWindowResource{}
var _ resource.ResourceWithImportState = &MaintenanceWindowResource{}

// MaintenanceWindowResource defines the resource implementation.
type MaintenanceWindowResource struct {
	client *Client
}

// MaintenanceWindowResourceModel describes the resource data model.
type MaintenanceWindowResourceModel struct {
	ID                   types.String `tfsdk:"id"`
	Name                 types.String `tfsdk:"name"`
	Reason               types.String `tfsdk:"reason"`
	StartsAt             types.String `tfsdk:"starts_at"`
	EndsAt               types.String `tfsdk:"ends_at"`
	SuppressAlerts       types.Bool   `tfsdk:"suppress_alerts"`
	Recurring            types.Bool   `tfsdk:"recurring"`
	RecurrenceRule       types.String `tfsdk:"recurrence_rule"`
	Timezone             types.String `tfsdk:"timezone"`
	ExcludeFromUptime    types.Bool   `tfsdk:"exclude_from_uptime"`
	AnnounceOnStatusPage types.Bool   `tfsdk:"announce_on_status_page"`
	PublicTitle          types.String `tfsdk:"public_title"`
	SiteID               types.String `tfsdk:"site_id"`
	DeviceID             types.String `tfsdk:"device_id"`
	InsertedAt           types.String `tfsdk:"inserted_at"`
}

// NewMaintenanceWindowResource creates a new maintenance window resource.
func NewMaintenanceWindowResource() resource.Resource {
	return &MaintenanceWindowResource{}
}

func (r *MaintenanceWindowResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_maintenance_window"
}

func (r *MaintenanceWindowResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a TowerOps maintenance window. Maintenance windows suppress alerts during planned work periods.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "The unique identifier of the maintenance window.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Description: "The name of the maintenance window.",
				Required:    true,
			},
			"reason": schema.StringAttribute{
				Description: "The reason for the maintenance window.",
				Optional:    true,
			},
			"starts_at": schema.StringAttribute{
				Description: "The start time of the maintenance window in ISO 8601 format (e.g. 2024-01-15T02:00:00Z).",
				Required:    true,
			},
			"ends_at": schema.StringAttribute{
				Description: "The end time of the maintenance window in ISO 8601 format (e.g. 2024-01-15T06:00:00Z).",
				Required:    true,
			},
			"suppress_alerts": schema.BoolAttribute{
				Description: "Whether to suppress alerts during the maintenance window. Defaults to true.",
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(true),
			},
			"recurring": schema.BoolAttribute{
				Description: "Whether the window repeats on recurrence_rule. Defaults to false.",
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
			},
			"recurrence_rule": schema.StringAttribute{
				Description: "iCalendar RRULE for a recurring window, e.g. FREQ=WEEKLY;BYDAY=SU.",
				Optional:    true,
			},
			"timezone": schema.StringAttribute{
				Description: "IANA time zone the recurrence is evaluated in. Defaults to Etc/UTC.",
				Optional:    true,
				Computed:    true,
				Default:     stringdefault.StaticString("Etc/UTC"),
			},
			"exclude_from_uptime": schema.BoolAttribute{
				Description: "Whether downtime during the window is excluded from uptime figures. Defaults to true.",
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(true),
			},
			"announce_on_status_page": schema.BoolAttribute{
				Description: "Whether the window is announced on the public status page. Defaults to false.",
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
			},
			"public_title": schema.StringAttribute{
				Description: "Title shown on the status page when the window is announced.",
				Optional:    true,
			},
			"site_id": schema.StringAttribute{
				Description: "The site to apply the maintenance window to. If omitted, applies to all sites.",
				Optional:    true,
			},
			"device_id": schema.StringAttribute{
				Description: "The device to apply the maintenance window to. If omitted, applies to all devices.",
				Optional:    true,
			},
			"inserted_at": schema.StringAttribute{
				Description: "The timestamp when the maintenance window was created.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func (r *MaintenanceWindowResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *MaintenanceWindowResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data MaintenanceWindowResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	created, err := r.client.CreateMaintenanceWindow(buildMaintenanceWindowFromModel(&data))
	if err != nil {
		resp.Diagnostics.AddError("Failed to create maintenance window", err.Error())
		return
	}

	applyMaintenanceWindowToModel(&data, created)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *MaintenanceWindowResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data MaintenanceWindowResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	window, err := r.client.GetMaintenanceWindow(data.ID.ValueString())
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Failed to read maintenance window", err.Error())
		return
	}

	applyMaintenanceWindowToModel(&data, window)
	// A refresh takes the server's times so out-of-band edits show as drift.
	data.StartsAt = types.StringValue(window.StartsAt)
	data.EndsAt = types.StringValue(window.EndsAt)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *MaintenanceWindowResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data MaintenanceWindowResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	window := buildMaintenanceWindowFromModel(&data)

	updated, err := r.client.UpdateMaintenanceWindow(data.ID.ValueString(), window)
	if errors.Is(err, ErrNotFound) {
		updated, err = r.client.CreateMaintenanceWindow(window)
		if err != nil {
			resp.Diagnostics.AddError("Failed to create maintenance window (after 404 on update)", err.Error())
			return
		}
	} else if err != nil {
		resp.Diagnostics.AddError("Failed to update maintenance window", err.Error())
		return
	}

	applyMaintenanceWindowToModel(&data, updated)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *MaintenanceWindowResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data MaintenanceWindowResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.DeleteMaintenanceWindow(data.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Failed to delete maintenance window", err.Error())
		return
	}
}

func (r *MaintenanceWindowResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// buildMaintenanceWindowFromModel converts the Terraform model to the API body.
func buildMaintenanceWindowFromModel(data *MaintenanceWindowResourceModel) MaintenanceWindowAPI {
	return MaintenanceWindowAPI{
		Name:                 data.Name.ValueString(),
		StartsAt:             data.StartsAt.ValueString(),
		EndsAt:               data.EndsAt.ValueString(),
		Reason:               stringPtr(data.Reason),
		Recurring:            boolPtr(data.Recurring),
		RecurrenceRule:       stringPtr(data.RecurrenceRule),
		Timezone:             stringPtr(data.Timezone),
		SuppressAlerts:       boolPtr(data.SuppressAlerts),
		ExcludeFromUptime:    boolPtr(data.ExcludeFromUptime),
		AnnounceOnStatusPage: boolPtr(data.AnnounceOnStatusPage),
		PublicTitle:          stringPtr(data.PublicTitle),
		SiteID:               stringPtr(data.SiteID),
		DeviceID:             stringPtr(data.DeviceID),
	}
}

// applyMaintenanceWindowToModel maps an API response onto the model.
// After a write, starts_at and ends_at keep their configured spelling,
// because the API may render the same instant differently; Read refreshes
// them.
func applyMaintenanceWindowToModel(data *MaintenanceWindowResourceModel, window *MaintenanceWindowAPI) {
	data.ID = types.StringValue(window.ID)
	data.Name = types.StringValue(window.Name)
	data.InsertedAt = types.StringValue(window.InsertedAt)
	if data.StartsAt.IsNull() || data.StartsAt.IsUnknown() {
		data.StartsAt = types.StringValue(window.StartsAt)
	}
	if data.EndsAt.IsNull() || data.EndsAt.IsUnknown() {
		data.EndsAt = types.StringValue(window.EndsAt)
	}
	data.Reason = stringValue(window.Reason)
	data.Recurring = computedBool(data.Recurring, window.Recurring)
	data.RecurrenceRule = stringValue(window.RecurrenceRule)
	data.Timezone = computedString(data.Timezone, window.Timezone)
	data.SuppressAlerts = computedBool(data.SuppressAlerts, window.SuppressAlerts)
	data.ExcludeFromUptime = computedBool(data.ExcludeFromUptime, window.ExcludeFromUptime)
	data.AnnounceOnStatusPage = computedBool(data.AnnounceOnStatusPage, window.AnnounceOnStatusPage)
	data.PublicTitle = stringValue(window.PublicTitle)
	data.SiteID = stringValue(window.SiteID)
	data.DeviceID = stringValue(window.DeviceID)
}
