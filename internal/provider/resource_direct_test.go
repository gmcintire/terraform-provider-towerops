package provider

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type resourceOperation string

const (
	operationCreate resourceOperation = "create"
	operationRead   resourceOperation = "read"
	operationUpdate resourceOperation = "update"
	operationDelete resourceOperation = "delete"
)

type directResourceCase struct {
	name      string
	factory   func() resource.Resource
	model     func(id string) any
	apiRecord map[string]any
}

func testStringSet(t *testing.T, values ...string) types.Set {
	t.Helper()
	set, diags := types.SetValueFrom(context.Background(), types.StringType, values)
	if diags.HasError() {
		t.Fatalf("create string set: %v", diags)
	}
	return set
}

func testStringList(t *testing.T, values ...string) types.List {
	t.Helper()
	list, diags := types.ListValueFrom(context.Background(), types.StringType, values)
	if diags.HasError() {
		t.Fatalf("create string list: %v", diags)
	}
	return list
}

func directStringOrNull(value string) types.String {
	if value == "" {
		return types.StringNull()
	}
	return types.StringValue(value)
}

func directResourceCases(t *testing.T) []directResourceCase {
	t.Helper()

	return []directResourceCase{
		{
			name:    "site",
			factory: NewSiteResource,
			model: func(id string) any {
				return &SiteResourceModel{
					ID:   directStringOrNull(id),
					Name: types.StringValue("site"),
				}
			},
			apiRecord: map[string]any{
				"id": "site-1", "name": "site", "description": "desc", "location": "loc",
				"address": "address", "latitude": 45.5, "longitude": -122.5,
				"contact_name": "contact", "contact_phone": "555", "access_notes": "notes",
				"gate_code": "gate", "power_feed": "feed", "landlord": "landlord",
				"circuit_id": "circuit", "display_order": 7, "snmp_community_set": true,
				"snmp_version": "2c", "snmp_port": 161, "snmp_transport": "udp",
				"agent_token_id": "agent-1", "parent_site_id": "parent-1",
				"organization_id": "org-1", "inserted_at": "2026-01-01T00:00:00Z",
			},
		},
		{
			name:    "device",
			factory: NewDeviceResource,
			model: func(id string) any {
				return &DeviceResourceModel{
					ID:        directStringOrNull(id),
					IPAddress: types.StringValue("192.0.2.10"),
				}
			},
			apiRecord: map[string]any{
				"id": "device-1", "site_id": "site-1", "organization_id": "org-1",
				"name": "device", "ip_address": "192.0.2.10", "description": "desc",
				"monitoring_enabled": true, "check_interval_seconds": 300,
				"snmp_enabled": true, "snmp_version": "3", "snmp_port": 161,
				"snmp_transport": "tcp", "ping_interval_seconds": 60,
				"purchased_on": "2025-01-01", "warranty_expires_on": "2027-01-01",
				"eol_on": "2028-01-01", "device_role": "router",
				"snmpv3_security_level": "authPriv", "snmpv3_username": "snmp",
				"snmpv3_auth_protocol": "SHA", "snmpv3_auth_password_set": true,
				"snmpv3_priv_protocol": "AES", "snmpv3_priv_password_set": true,
				"inserted_at": "2026-01-01T00:00:00Z",
			},
		},
		{
			name:    "check",
			factory: NewCheckResource,
			model: func(id string) any {
				return &CheckResourceModel{
					ID:                   directStringOrNull(id),
					Name:                 types.StringValue("check"),
					CheckType:            types.StringValue("http"),
					Description:          types.StringValue("desc"),
					Enabled:              types.BoolValue(true),
					Alerting:             types.BoolValue(true),
					DeviceID:             types.StringValue("device-1"),
					AgentTokenID:         types.StringValue("agent-1"),
					IntervalSeconds:      types.Int64Value(60),
					TimeoutMs:            types.Int64Value(5000),
					RetryIntervalSeconds: types.Int64Value(30),
					MaxCheckAttempts:     types.Int64Value(3),
					RequestHeaders:       types.MapNull(types.StringType),
				}
			},
			apiRecord: map[string]any{
				"id": "check-1", "name": "check", "check_type": "http", "description": "desc",
				"enabled": true, "alerting": true, "device_id": "device-1",
				"agent_token_id": "agent-1", "interval_seconds": 60, "timeout_ms": 5000,
				"retry_interval_seconds": 30, "max_check_attempts": 3,
				"config": map[string]any{
					"url": "https://example.com", "method": "GET", "expected_status": 200,
					"verify_ssl": true, "follow_redirects": true, "regex": "ok",
					"headers": map[string]any{"x-test": "yes"}, "body": "body",
				},
				"current_state": 0, "current_state_type": "hard",
				"last_check_at": "2026-01-01T00:00:00Z", "inserted_at": "2026-01-01T00:00:00Z",
			},
		},
		{
			name:    "schedule",
			factory: NewScheduleResource,
			model: func(id string) any {
				return &ScheduleResourceModel{
					ID:          directStringOrNull(id),
					Name:        types.StringValue("schedule"),
					Description: types.StringValue("desc"),
					Timezone:    types.StringValue("UTC"),
				}
			},
			apiRecord: map[string]any{
				"id": "schedule-1", "name": "schedule", "description": "desc",
				"timezone": "UTC", "inserted_at": "2026-01-01T00:00:00Z",
			},
		},
		{
			name:    "escalation policy",
			factory: NewEscalationPolicyResource,
			model: func(id string) any {
				return &EscalationPolicyResourceModel{
					ID:          directStringOrNull(id),
					Name:        types.StringValue("policy"),
					SiteIDs:     types.SetNull(types.StringType),
					DeviceRoles: types.SetNull(types.StringType),
					AlertTypes:  types.SetNull(types.StringType),
					CheckTypes:  types.SetNull(types.StringType),
				}
			},
			apiRecord: map[string]any{
				"id": "policy-1", "name": "policy", "description": "desc", "repeat_count": 2,
				"ack_repage_minutes": 15, "minimum_severity": 1, "routing_order": 10,
				"site_ids": []string{"site-1"}, "device_roles": []string{"router"},
				"alert_types": []string{"device"}, "check_types": []string{"ping"},
				"inserted_at": "2026-01-01T00:00:00Z",
			},
		},
		{
			name:    "agent",
			factory: NewAgentResource,
			model: func(id string) any {
				return &AgentResourceModel{
					ID:       directStringOrNull(id),
					Name:     types.StringValue("agent"),
					Metadata: types.MapNull(types.StringType),
				}
			},
			apiRecord: map[string]any{
				"id": "agent-1", "name": "agent", "token": "secret", "last_ip": "192.0.2.1",
				"metadata":     map[string]any{"version": "1.0", "nested": map[string]any{"a": 1}, "nil": nil},
				"device_count": 2, "inserted_at": "2026-01-01T00:00:00Z",
			},
		},
		{
			name:    "integration",
			factory: NewIntegrationResource,
			model: func(id string) any {
				return &IntegrationResourceModel{
					ID:           directStringOrNull(id),
					ProviderType: types.StringValue("sonar"),
					Config:       types.MapNull(types.BoolType),
				}
			},
			apiRecord: map[string]any{
				"id": "integration-1", "provider": "sonar", "enabled": true,
				"sync_interval_minutes": 30, "last_synced_at": "2026-01-01T00:00:00Z",
				"last_sync_status": "success", "last_sync_message": "done",
				"inserted_at": "2026-01-01T00:00:00Z", "updated_at": "2026-01-01T00:00:00Z",
			},
		},
		{
			name:    "maintenance window",
			factory: NewMaintenanceWindowResource,
			model: func(id string) any {
				return &MaintenanceWindowResourceModel{
					ID:       directStringOrNull(id),
					Name:     types.StringValue("window"),
					StartsAt: types.StringValue("2026-01-01T00:00:00Z"),
					EndsAt:   types.StringValue("2026-01-01T01:00:00Z"),
				}
			},
			apiRecord: map[string]any{
				"id": "window-1", "name": "window", "reason": "maintenance",
				"starts_at": "2026-01-01T00:00:00Z", "ends_at": "2026-01-01T01:00:00Z",
				"recurring": true, "recurrence_rule": "FREQ=WEEKLY", "timezone": "UTC",
				"suppress_alerts": true, "exclude_from_uptime": true,
				"announce_on_status_page": true, "public_title": "Maintenance",
				"site_id": "site-1", "device_id": "device-1",
				"inserted_at": "2026-01-01T00:00:00Z",
			},
		},
		{
			name:    "organization",
			factory: NewOrganizationResource,
			model: func(id string) any {
				return &OrganizationResourceModel{
					ID:       directStringOrNull(id),
					UseSites: types.BoolValue(true),
				}
			},
			apiRecord: map[string]any{
				"id": "org-1", "name": "org", "slug": "org", "subscription_plan": "paid",
				"use_sites": true, "snmp_community_set": true, "snmp_version": "2c",
				"snmp_port": 161, "snmp_transport": "udp", "snmpv3_security_level": "authPriv",
				"snmpv3_username": "snmp", "snmpv3_auth_protocol": "SHA",
				"snmpv3_priv_protocol": "AES", "mikrotik_enabled": true,
				"mikrotik_username": "mikrotik", "mikrotik_port": 8729,
				"mikrotik_ssh_port": 22, "mikrotik_use_ssl": true,
				"default_agent_token_id": "agent-1", "weather_units": "metric",
				"temperature_units": "celsius", "inserted_at": "2026-01-01T00:00:00Z",
				"updated_at": "2026-01-01T00:00:00Z",
			},
		},
		{
			name:    "webhook endpoint",
			factory: NewWebhookEndpointResource,
			model: func(id string) any {
				return &WebhookEndpointResourceModel{
					ID:     directStringOrNull(id),
					URL:    types.StringValue("https://example.com/hook"),
					Events: testStringList(t, "alert.triggered"),
				}
			},
			apiRecord: map[string]any{
				"id": "webhook-1", "name": "hook", "url": "https://example.com/hook",
				"secret": "secret", "events": []string{"alert.triggered"}, "active": true,
				"consecutive_failures": 2, "last_delivery_at": "2026-01-01T00:00:00Z",
				"last_delivery_status": "success", "created_at": "2026-01-01T00:00:00Z",
			},
		},
	}
}

func configuredDirectResource(t *testing.T, factory func() resource.Resource, client *Client) resource.Resource {
	t.Helper()

	r := factory()
	configurable, ok := r.(resource.ResourceWithConfigure)
	if !ok {
		t.Fatalf("resource does not implement configure")
	}
	var resp resource.ConfigureResponse
	configurable.Configure(context.Background(), resource.ConfigureRequest{ProviderData: client}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("configure resource: %v", resp.Diagnostics)
	}
	return r
}

func staticRecordClient(t *testing.T, record map[string]any) *Client {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		if err := json.NewEncoder(w).Encode(map[string]any{"data": record}); err != nil {
			t.Errorf("encode response: %v", err)
		}
	}))
	t.Cleanup(server.Close)
	return NewClient("token", server.URL)
}

func failingAPIClient(t *testing.T, status int) *Client {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(`{"error":{"code":"internal_error","message":"boom"}}`))
	}))
	t.Cleanup(server.Close)
	return NewClient("token", server.URL)
}

func recreateAPIClient(t *testing.T, record map[string]any, createFails bool) *Client {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.Method {
		case http.MethodPatch:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error":{"code":"not_found","message":"missing"}}`))
		case http.MethodPost:
			if createFails {
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"error":{"code":"internal_error","message":"boom"}}`))
				return
			}
			w.WriteHeader(http.StatusCreated)
			if err := json.NewEncoder(w).Encode(map[string]any{"data": record}); err != nil {
				t.Errorf("encode response: %v", err)
			}
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	}))
	t.Cleanup(server.Close)
	return NewClient("token", server.URL)
}

func callResourceOperation(r resource.Resource, operation resourceOperation, plan tfsdk.Plan, state tfsdk.State) diag.Diagnostics {
	ctx := context.Background()
	schemaResp := testResourceSchema(&testing.T{}, r)
	emptyState := tfsdk.State{Schema: schemaResp.Schema}

	switch operation {
	case operationCreate:
		resp := &resource.CreateResponse{State: emptyState}
		r.Create(ctx, resource.CreateRequest{Plan: plan}, resp)
		return resp.Diagnostics
	case operationRead:
		resp := &resource.ReadResponse{State: emptyState}
		r.Read(ctx, resource.ReadRequest{State: state}, resp)
		return resp.Diagnostics
	case operationUpdate:
		resp := &resource.UpdateResponse{State: emptyState}
		r.Update(ctx, resource.UpdateRequest{Plan: plan, State: state}, resp)
		return resp.Diagnostics
	case operationDelete:
		resp := &resource.DeleteResponse{State: emptyState}
		r.Delete(ctx, resource.DeleteRequest{State: state}, resp)
		return resp.Diagnostics
	default:
		panic("unknown operation")
	}
}

func TestDirectResources_CRUDSuccess(t *testing.T) {
	for _, tc := range directResourceCases(t) {
		t.Run(tc.name, func(t *testing.T) {
			r := configuredDirectResource(t, tc.factory, staticRecordClient(t, tc.apiRecord))
			plan := testPlanFor(t, r, tc.model(""))
			state := testStateFor(t, r, tc.model("id-1"))

			for _, operation := range []resourceOperation{operationCreate, operationRead, operationUpdate, operationDelete} {
				if tc.name == "agent" && operation == operationUpdate {
					continue
				}
				t.Run(string(operation), func(t *testing.T) {
					diags := callResourceOperation(r, operation, plan, state)
					if diags.HasError() {
						t.Fatalf("%s diagnostics: %v", operation, diags)
					}
				})
			}
		})
	}
}

func TestDirectResources_InputDiagnostics(t *testing.T) {
	for _, tc := range directResourceCases(t) {
		t.Run(tc.name, func(t *testing.T) {
			r := configuredDirectResource(t, tc.factory, failingAPIClient(t, http.StatusInternalServerError))
			schemaResp := testResourceSchema(t, r)
			invalidPlan := tfsdk.Plan{Schema: schemaResp.Schema}
			invalidState := tfsdk.State{Schema: schemaResp.Schema}

			for _, operation := range []resourceOperation{operationCreate, operationRead, operationUpdate, operationDelete} {
				if tc.name == "agent" && operation == operationUpdate {
					continue
				}
				if tc.name == "organization" && operation == operationDelete {
					continue
				}
				t.Run(string(operation), func(t *testing.T) {
					diags := callResourceOperation(r, operation, invalidPlan, invalidState)
					if !diags.HasError() {
						t.Fatalf("expected %s input diagnostics", operation)
					}
				})
			}
		})
	}
}

func TestDirectResources_APIErrors(t *testing.T) {
	for _, tc := range directResourceCases(t) {
		t.Run(tc.name, func(t *testing.T) {
			r := configuredDirectResource(t, tc.factory, failingAPIClient(t, http.StatusInternalServerError))
			plan := testPlanFor(t, r, tc.model("id-1"))
			state := testStateFor(t, r, tc.model("id-1"))

			for _, operation := range []resourceOperation{operationCreate, operationRead, operationUpdate, operationDelete} {
				if tc.name == "agent" && operation == operationUpdate {
					continue
				}
				if tc.name == "organization" && operation == operationDelete {
					continue
				}
				t.Run(string(operation), func(t *testing.T) {
					diags := callResourceOperation(r, operation, plan, state)
					if !diags.HasError() {
						t.Fatalf("expected %s API error diagnostics", operation)
					}
				})
			}
		})
	}
}

func TestDirectResources_ReadNotFoundRemovesState(t *testing.T) {
	for _, tc := range directResourceCases(t) {
		t.Run(tc.name, func(t *testing.T) {
			r := configuredDirectResource(t, tc.factory, failingAPIClient(t, http.StatusNotFound))
			plan := testPlanFor(t, r, tc.model("id-1"))
			state := testStateFor(t, r, tc.model("id-1"))

			diags := callResourceOperation(r, operationRead, plan, state)
			if diags.HasError() {
				t.Fatalf("expected deleted resource to be removed without error: %v", diags)
			}
		})
	}
}

func TestDirectResources_UpdateRecreateAfterNotFound(t *testing.T) {
	for _, tc := range directResourceCases(t) {
		if tc.name == "organization" || tc.name == "webhook endpoint" || tc.name == "agent" {
			continue
		}
		t.Run(tc.name, func(t *testing.T) {
			r := configuredDirectResource(t, tc.factory, recreateAPIClient(t, tc.apiRecord, false))
			plan := testPlanFor(t, r, tc.model("id-1"))
			state := testStateFor(t, r, tc.model("id-1"))

			diags := callResourceOperation(r, operationUpdate, plan, state)
			if diags.HasError() {
				t.Fatalf("expected recreate after 404 to succeed: %v", diags)
			}
		})
	}
}

func TestDirectResources_UpdateRecreateFailure(t *testing.T) {
	for _, tc := range directResourceCases(t) {
		if tc.name == "organization" || tc.name == "webhook endpoint" || tc.name == "agent" {
			continue
		}
		t.Run(tc.name, func(t *testing.T) {
			r := configuredDirectResource(t, tc.factory, recreateAPIClient(t, tc.apiRecord, true))
			plan := testPlanFor(t, r, tc.model("id-1"))
			state := testStateFor(t, r, tc.model("id-1"))

			diags := callResourceOperation(r, operationUpdate, plan, state)
			if !diags.HasError() {
				t.Fatalf("expected recreate failure diagnostics")
			}
		})
	}
}

func TestDirectResources_ConfigureWrongType(t *testing.T) {
	for _, tc := range directResourceCases(t) {
		t.Run(tc.name, func(t *testing.T) {
			r := tc.factory()
			configurable := r.(resource.ResourceWithConfigure)
			var resp resource.ConfigureResponse
			configurable.Configure(context.Background(), resource.ConfigureRequest{ProviderData: "wrong"}, &resp)
			if !resp.Diagnostics.HasError() {
				t.Fatalf("expected configure type error")
			}
		})
	}
}

func TestDirectResources_ImportState(t *testing.T) {
	for _, tc := range directResourceCases(t) {
		t.Run(tc.name, func(t *testing.T) {
			r := tc.factory()
			importable, ok := r.(resource.ResourceWithImportState)
			if !ok {
				t.Fatalf("resource does not implement import")
			}
			resp := &resource.ImportStateResponse{State: testStateFor(t, r, tc.model(""))}
			importable.ImportState(context.Background(), resource.ImportStateRequest{ID: "imported-id"}, resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("import diagnostics: %v", resp.Diagnostics)
			}
		})
	}
}

func TestDirectResources_AgentUpdateUnsupported(t *testing.T) {
	r := NewAgentResource()
	schemaResp := testResourceSchema(t, r)
	resp := &resource.UpdateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	r.Update(context.Background(), resource.UpdateRequest{}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatalf("expected agent update diagnostic")
	}
}

func TestDirectResources_Metadata(t *testing.T) {
	for _, tc := range directResourceCases(t) {
		t.Run(tc.name, func(t *testing.T) {
			var resp resource.MetadataResponse
			tc.factory().Metadata(context.Background(), resource.MetadataRequest{ProviderTypeName: "towerops"}, &resp)
			if resp.TypeName == "" {
				t.Fatalf("expected type name")
			}
		})
	}
}

func TestDirectResources_ConfigureNilProviderData(t *testing.T) {
	for _, tc := range directResourceCases(t) {
		t.Run(tc.name, func(t *testing.T) {
			configurable := tc.factory().(resource.ResourceWithConfigure)
			var resp resource.ConfigureResponse
			configurable.Configure(context.Background(), resource.ConfigureRequest{}, &resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("nil provider data should be ignored: %v", resp.Diagnostics)
			}
		})
	}
}

func TestDirectResources_OrganizationDeleteNoop(t *testing.T) {
	r := NewOrganizationResource()
	resp := &resource.DeleteResponse{}
	r.Delete(context.Background(), resource.DeleteRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("organization delete should be a no-op: %v", resp.Diagnostics)
	}
}

func TestDirectResources_CRUDSuccessEmptyResponses(t *testing.T) {
	emptyRecord := map[string]any{}
	for _, tc := range directResourceCases(t) {
		t.Run(tc.name, func(t *testing.T) {
			r := configuredDirectResource(t, tc.factory, staticRecordClient(t, emptyRecord))
			plan := testPlanFor(t, r, tc.model(""))
			state := testStateFor(t, r, tc.model("id-1"))

			for _, operation := range []resourceOperation{operationCreate, operationRead, operationUpdate, operationDelete} {
				if tc.name == "agent" && operation == operationUpdate {
					continue
				}
				t.Run(string(operation), func(t *testing.T) {
					diags := callResourceOperation(r, operation, plan, state)
					if diags.HasError() {
						t.Fatalf("%s diagnostics: %v", operation, diags)
					}
				})
			}
		})
	}
}

func TestDirectResources_NestedUnknownValueDiagnostics(t *testing.T) {
	ctx := context.Background()

	t.Run("escalation policy create", func(t *testing.T) {
		r := configuredDirectResource(t, NewEscalationPolicyResource, failingAPIClient(t, http.StatusInternalServerError))
		badSet := types.SetValueMust(types.StringType, []attr.Value{types.StringUnknown()})
		model := &EscalationPolicyResourceModel{
			Name:        types.StringValue("policy"),
			SiteIDs:     badSet,
			DeviceRoles: types.SetNull(types.StringType),
			AlertTypes:  types.SetNull(types.StringType),
			CheckTypes:  types.SetNull(types.StringType),
		}
		plan := testPlanFor(t, r, model)
		state := testStateFor(t, r, model)
		if diags := callResourceOperation(r, operationCreate, plan, state); !diags.HasError() {
			t.Fatalf("expected create diagnostics")
		}
		if diags := callResourceOperation(r, operationUpdate, plan, state); !diags.HasError() {
			t.Fatalf("expected update diagnostics")
		}
	})

	t.Run("integration", func(t *testing.T) {
		r := configuredDirectResource(t, NewIntegrationResource, failingAPIClient(t, http.StatusInternalServerError))
		badConfig := types.MapValueMust(types.BoolType, map[string]attr.Value{"write_back_notes": types.BoolUnknown()})
		model := &IntegrationResourceModel{
			ID:           types.StringValue("integration-1"),
			ProviderType: types.StringValue("sonar"),
			Config:       badConfig,
		}
		plan := testPlanFor(t, r, model)
		state := testStateFor(t, r, model)
		if diags := callResourceOperation(r, operationCreate, plan, state); !diags.HasError() {
			t.Fatalf("expected create diagnostics")
		}
		if diags := callResourceOperation(r, operationUpdate, plan, state); !diags.HasError() {
			t.Fatalf("expected update diagnostics")
		}
	})

	t.Run("webhook endpoint", func(t *testing.T) {
		r := configuredDirectResource(t, NewWebhookEndpointResource, failingAPIClient(t, http.StatusInternalServerError))
		badEvents := types.ListValueMust(types.StringType, []attr.Value{types.StringUnknown()})
		model := &WebhookEndpointResourceModel{
			ID:     types.StringValue("webhook-1"),
			URL:    types.StringValue("https://example.com/hook"),
			Events: badEvents,
		}
		plan := testPlanFor(t, r, model)
		state := testStateFor(t, r, model)
		if diags := callResourceOperation(r, operationCreate, plan, state); !diags.HasError() {
			t.Fatalf("expected create diagnostics")
		}
		if diags := callResourceOperation(r, operationUpdate, plan, state); !diags.HasError() {
			t.Fatalf("expected update diagnostics")
		}
	})

	_ = ctx
}

func TestDirectResources_WebhookNotFoundBehavior(t *testing.T) {
	r := configuredDirectResource(t, NewWebhookEndpointResource, failingAPIClient(t, http.StatusNotFound))
	model := &WebhookEndpointResourceModel{
		ID:     types.StringValue("webhook-1"),
		URL:    types.StringValue("https://example.com/hook"),
		Events: testStringList(t, "alert.triggered"),
	}
	plan := testPlanFor(t, r, model)
	state := testStateFor(t, r, model)

	if diags := callResourceOperation(r, operationUpdate, plan, state); !diags.HasError() {
		t.Fatalf("expected update not found diagnostics")
	}
	if diags := callResourceOperation(r, operationDelete, plan, state); diags.HasError() {
		t.Fatalf("delete not found should be ignored: %v", diags)
	}
}
