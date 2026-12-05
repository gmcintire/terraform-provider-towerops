package provider

import (
	"context"
	"errors"
	"fmt"
	"sort"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.Resource = &IntegrationResource{}
var _ resource.ResourceWithImportState = &IntegrationResource{}

// IntegrationResource defines the resource implementation.
type IntegrationResource struct {
	client *Client
}

// IntegrationResourceModel describes the resource data model.
type IntegrationResourceModel struct {
	ID                  types.String `tfsdk:"id"`
	ProviderType        types.String `tfsdk:"provider_type"`
	Enabled             types.Bool   `tfsdk:"enabled"`
	SyncIntervalMinutes types.Int64  `tfsdk:"sync_interval_minutes"`
	APIKey              types.String `tfsdk:"api_key"`
	APISecret           types.String `tfsdk:"api_secret"`
	APIToken            types.String `tfsdk:"api_token"`
	ClientID            types.String `tfsdk:"client_id"`
	ClientSecret        types.String `tfsdk:"client_secret"`
	APIURL              types.String `tfsdk:"api_url"`
	InstanceURL         types.String `tfsdk:"instance_url"`
	WebhookToken        types.String `tfsdk:"webhook_token"`
	WebhookKey          types.String `tfsdk:"webhook_key"`
	Config              types.Map    `tfsdk:"config"`
	LastSyncedAt        types.String `tfsdk:"last_synced_at"`
	LastSyncStatus      types.String `tfsdk:"last_sync_status"`
	LastSyncMessage     types.String `tfsdk:"last_sync_message"`
	InsertedAt          types.String `tfsdk:"inserted_at"`
	UpdatedAt           types.String `tfsdk:"updated_at"`
}

// integrationCredential is a write-only vendor credential attribute. The
// API never returns credentials, so state keeps the configured value.
func integrationCredential(description string, sensitive bool) schema.StringAttribute {
	return schema.StringAttribute{
		Description: description + " Write-only: the API never returns it, so Terraform cannot detect out-of-band changes.",
		Optional:    true,
		Sensitive:   sensitive,
	}
}

// NewIntegrationResource creates a new integration resource.
func NewIntegrationResource() resource.Resource {
	return &IntegrationResource{}
}

func (r *IntegrationResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_integration"
}

func (r *IntegrationResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a TowerOps integration with third-party services.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "The unique identifier of the integration.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"provider_type": schema.StringAttribute{
				Description: "The integration provider: preseem, gaiia, pagerduty, quo, sonar, splynx, visp, mikrotik, inbound_alerts, connectwise, halo, telnyx or twilio.",
				Required:    true,
			},
			"enabled": schema.BoolAttribute{
				Description: "Whether the integration is enabled. Defaults to true.",
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(true),
			},
			"sync_interval_minutes": schema.Int64Attribute{
				Description: "How often the integration syncs, in minutes. Unset keeps the server's value.",
				Optional:    true,
				Computed:    true,
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"api_key":       integrationCredential("Vendor API key.", true),
			"api_secret":    integrationCredential("Vendor API secret, for key and secret providers such as Splynx.", true),
			"api_token":     integrationCredential("Vendor API token, for token providers such as Sonar.", true),
			"client_id":     integrationCredential("OAuth client ID, for client-credentials providers such as Halo.", false),
			"client_secret": integrationCredential("OAuth client secret, for client-credentials providers such as Halo.", true),
			"api_url":       integrationCredential("Vendor API base URL. Stored on whichever URL field the provider's client reads.", false),
			"instance_url":  integrationCredential("Vendor instance URL, for providers that name it instance_url.", false),
			"webhook_token": integrationCredential("Shared secret a MikroTik router presents in the X-TowerOps-Token header.", true),
			"webhook_key":   integrationCredential("Inbound webhook signing key.", true),
			"config": schema.MapAttribute{
				Description: "Provider-specific switches: write_back_notes, include_identifiers, vendor_credit, import_adopt_names. Merged over the stored switches. Write-only.",
				ElementType: types.BoolType,
				Optional:    true,
			},
			"inserted_at": schema.StringAttribute{
				Description: "The timestamp when the integration was created.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"last_synced_at": schema.StringAttribute{
				Description: "The timestamp of the integration's last sync attempt.",
				Computed:    true,
			},
			"last_sync_status": schema.StringAttribute{
				Description: "The outcome of the integration's last sync attempt.",
				Computed:    true,
			},
			"last_sync_message": schema.StringAttribute{
				Description: "Detail reported by the integration's last sync attempt, such as an upstream error.",
				Computed:    true,
			},
			"updated_at": schema.StringAttribute{
				Description: "The timestamp when the integration was last modified.",
				Computed:    true,
			},
		},
	}
}

func (r *IntegrationResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *IntegrationResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data IntegrationResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	integration := buildIntegrationFromModel(ctx, &data, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	created, err := r.client.CreateIntegration(integration)
	if err != nil {
		resp.Diagnostics.AddError("Failed to create integration", err.Error())
		return
	}

	applyIntegrationToModel(&data, created)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *IntegrationResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data IntegrationResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	integration, err := r.client.GetIntegration(data.ID.ValueString())
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Failed to read integration", err.Error())
		return
	}

	applyIntegrationToModel(&data, integration)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *IntegrationResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data, prior IntegrationResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &prior)...)
	if resp.Diagnostics.HasError() {
		return
	}

	integration := buildIntegrationFromModel(ctx, &data, &resp.Diagnostics)
	applyIntegrationRemovals(ctx, &prior, &data, &integration, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	updated, err := r.client.UpdateIntegration(data.ID.ValueString(), integration)
	if errors.Is(err, ErrNotFound) {
		updated, err = r.client.CreateIntegration(integration)
		if err != nil {
			resp.Diagnostics.AddError("Failed to create integration (after 404 on update)", err.Error())
			return
		}
	} else if err != nil {
		resp.Diagnostics.AddError("Failed to update integration", err.Error())
		return
	}

	applyIntegrationToModel(&data, updated)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *IntegrationResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data IntegrationResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.DeleteIntegration(data.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Failed to delete integration", err.Error())
		return
	}
}

func (r *IntegrationResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// buildIntegrationFromModel converts the Terraform model to the API
// request body, credentials included.
func buildIntegrationFromModel(ctx context.Context, data *IntegrationResourceModel, diags *diag.Diagnostics) integrationWithCredentials {
	integration := integrationWithCredentials{
		Provider:            data.ProviderType.ValueString(),
		Enabled:             boolPtr(data.Enabled),
		SyncIntervalMinutes: intPtr(data.SyncIntervalMinutes),
		APIKey:              stringPtr(data.APIKey),
		APISecret:           stringPtr(data.APISecret),
		APIToken:            stringPtr(data.APIToken),
		ClientID:            stringPtr(data.ClientID),
		ClientSecret:        stringPtr(data.ClientSecret),
		APIURL:              stringPtr(data.APIURL),
		InstanceURL:         stringPtr(data.InstanceURL),
		WebhookToken:        stringPtr(data.WebhookToken),
		WebhookKey:          stringPtr(data.WebhookKey),
	}

	if !data.Config.IsNull() && !data.Config.IsUnknown() {
		config := map[string]bool{}
		diags.Append(data.Config.ElementsAs(ctx, &config, false)...)
		integration.Config = config
	}

	return integration
}

// integrationCredentials maps each credential's API key to its model value.
func integrationCredentials(data *IntegrationResourceModel) map[string]types.String {
	return map[string]types.String{
		"api_key":       data.APIKey,
		"api_secret":    data.APISecret,
		"api_token":     data.APIToken,
		"client_id":     data.ClientID,
		"client_secret": data.ClientSecret,
		"api_url":       data.APIURL,
		"instance_url":  data.InstanceURL,
		"webhook_token": data.WebhookToken,
		"webhook_key":   data.WebhookKey,
	}
}

// applyIntegrationRemovals makes removals from config reach the server.
// The API keeps any credential or switch the request omits, so a credential
// that was in state and is now unset is sent as null, and a removed config
// switch is sent as false.
func applyIntegrationRemovals(ctx context.Context, prior, plan *IntegrationResourceModel, integration *integrationWithCredentials, diags *diag.Diagnostics) {
	planned := integrationCredentials(plan)
	for key, old := range integrationCredentials(prior) {
		if !old.IsNull() && planned[key].IsNull() {
			integration.Clear = append(integration.Clear, key)
		}
	}
	sort.Strings(integration.Clear)

	if prior.Config.IsNull() || prior.Config.IsUnknown() || plan.Config.IsUnknown() {
		return
	}
	old := map[string]bool{}
	diags.Append(prior.Config.ElementsAs(ctx, &old, false)...)
	for key := range old {
		if _, kept := integration.Config[key]; kept {
			continue
		}
		if integration.Config == nil {
			integration.Config = map[string]bool{}
		}
		integration.Config[key] = false
	}
}

// applyIntegrationToModel maps an API response onto the model. Credentials
// and config are write-only, so they keep their configured values.
func applyIntegrationToModel(data *IntegrationResourceModel, integration *Integration) {
	data.ID = types.StringValue(integration.ID)
	data.ProviderType = types.StringValue(integration.Provider)
	data.InsertedAt = types.StringValue(integration.InsertedAt)
	data.Enabled = computedBool(data.Enabled, integration.Enabled)
	data.SyncIntervalMinutes = computedInt(data.SyncIntervalMinutes, integration.SyncIntervalMinutes)
	data.LastSyncedAt = stringValue(integration.LastSyncedAt)
	data.LastSyncStatus = stringValue(integration.LastSyncStatus)
	data.LastSyncMessage = stringValue(integration.LastSyncMessage)
	data.UpdatedAt = types.StringValue(integration.UpdatedAt)
}
