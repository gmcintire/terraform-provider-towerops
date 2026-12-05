package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func testStringMap(t *testing.T, values map[string]string) types.Map {
	t.Helper()
	elements := make(map[string]attr.Value, len(values))
	for key, value := range values {
		elements[key] = types.StringValue(value)
	}
	result, diags := types.MapValue(types.StringType, elements)
	if diags.HasError() {
		t.Fatalf("create string map: %v", diags)
	}
	return result
}

func testBoolMap(t *testing.T, values map[string]bool) types.Map {
	t.Helper()
	elements := make(map[string]attr.Value, len(values))
	for key, value := range values {
		elements[key] = types.BoolValue(value)
	}
	result, diags := types.MapValue(types.BoolType, elements)
	if diags.HasError() {
		t.Fatalf("create bool map: %v", diags)
	}
	return result
}

func TestValueConverters(t *testing.T) {
	if stringPtr(types.StringNull()) != nil || stringPtr(types.StringUnknown()) != nil {
		t.Fatalf("null or unknown string should produce nil")
	}
	if got := stringPtr(types.StringValue("x")); got == nil || *got != "x" {
		t.Fatalf("stringPtr = %v", got)
	}

	if intPtr(types.Int64Null()) != nil || intPtr(types.Int64Unknown()) != nil {
		t.Fatalf("null or unknown int should produce nil")
	}
	if got := intPtr(types.Int64Value(7)); got == nil || *got != 7 {
		t.Fatalf("intPtr = %v", got)
	}

	if boolPtr(types.BoolNull()) != nil || boolPtr(types.BoolUnknown()) != nil {
		t.Fatalf("null or unknown bool should produce nil")
	}
	if got := boolPtr(types.BoolValue(true)); got == nil || !*got {
		t.Fatalf("boolPtr = %v", got)
	}

	if float64Ptr(types.Float64Null()) != nil || float64Ptr(types.Float64Unknown()) != nil {
		t.Fatalf("null or unknown float should produce nil")
	}
	if got := float64Ptr(types.Float64Value(1.5)); got == nil || *got != 1.5 {
		t.Fatalf("float64Ptr = %v", got)
	}

	if !stringValue(nil).IsNull() || stringValue(new("x")).ValueString() != "x" {
		t.Fatalf("stringValue did not map nil and value")
	}
	if !intValue(nil).IsNull() || intValue(new(7)).ValueInt64() != 7 {
		t.Fatalf("intValue did not map nil and value")
	}
	if !boolValue(nil).IsNull() || !boolValue(new(true)).ValueBool() {
		t.Fatalf("boolValue did not map nil and value")
	}
}

func TestComputedValueConverters(t *testing.T) {
	if got := computedString(types.StringValue("planned"), new("api")); got.ValueString() != "api" {
		t.Fatalf("computedString api value = %v", got)
	}
	if got := computedString(types.StringUnknown(), nil); !got.IsNull() {
		t.Fatalf("computedString unknown without API value = %v", got)
	}
	if got := computedString(types.StringValue("planned"), nil); got.ValueString() != "planned" {
		t.Fatalf("computedString planned fallback = %v", got)
	}

	if got := computedInt(types.Int64Value(1), new(2)); got.ValueInt64() != 2 {
		t.Fatalf("computedInt api value = %v", got)
	}
	if got := computedInt(types.Int64Unknown(), nil); !got.IsNull() {
		t.Fatalf("computedInt unknown without API value = %v", got)
	}
	if got := computedInt(types.Int64Value(1), nil); got.ValueInt64() != 1 {
		t.Fatalf("computedInt planned fallback = %v", got)
	}

	if got := computedBool(types.BoolValue(false), new(true)); !got.ValueBool() {
		t.Fatalf("computedBool api value = %v", got)
	}
	if got := computedBool(types.BoolUnknown(), nil); !got.IsNull() {
		t.Fatalf("computedBool unknown without API value = %v", got)
	}
	if got := computedBool(types.BoolValue(false), nil); got.ValueBool() {
		t.Fatalf("computedBool planned fallback = %v", got)
	}
}

func TestStringSliceAndSetConverters(t *testing.T) {
	ctx := context.Background()
	var diags diag.Diagnostics

	if got := stringSlicePtr(ctx, types.SetNull(types.StringType), &diags); got != nil {
		t.Fatalf("null set should produce nil slice")
	}
	if got := stringSlicePtr(ctx, types.SetUnknown(types.StringType), &diags); got != nil {
		t.Fatalf("unknown set should produce nil slice")
	}
	set := testStringSet(t, "a", "b")
	got := stringSlicePtr(ctx, set, &diags)
	if got == nil || len(*got) != 2 {
		t.Fatalf("known set should produce two values: %v", got)
	}
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}

	if got := stringSetValue(ctx, nil, &diags); got.IsNull() || len(got.Elements()) != 0 {
		t.Fatalf("nil slice should produce empty set: %v", got)
	}
	if got := stringSetValue(ctx, []string{"a"}, &diags); len(got.Elements()) != 1 {
		t.Fatalf("slice should produce one element set: %v", got)
	}
}

func TestAgentMetadataToMap(t *testing.T) {
	nullMap := agentMetadataToMap(nil)
	if !nullMap.IsNull() {
		t.Fatalf("nil metadata should produce null map: %v", nullMap)
	}

	result := agentMetadataToMap(map[string]any{
		"string": "value",
		"nil":    nil,
		"number": float64(2),
		"bad":    func() {},
	})
	elements := result.Elements()
	if elements["string"].(types.String).ValueString() != "value" {
		t.Fatalf("string metadata not preserved: %v", elements)
	}
	if elements["nil"].(types.String).ValueString() != "" {
		t.Fatalf("nil metadata should be empty: %v", elements)
	}
	if elements["number"].(types.String).ValueString() != "2" {
		t.Fatalf("number metadata should be JSON encoded: %v", elements)
	}
	if elements["bad"].(types.String).ValueString() == "" {
		t.Fatalf("unmarshalable metadata should use fmt fallback: %v", elements)
	}
}

func TestSiteHelpers(t *testing.T) {
	model := &SiteResourceModel{
		Name:             types.StringValue("site"),
		Description:      types.StringValue("description"),
		Location:         types.StringValue("location"),
		Address:          types.StringValue("address"),
		Latitude:         types.Float64Value(45.5),
		Longitude:        types.Float64Value(-122.5),
		ContactName:      types.StringValue("contact"),
		ContactPhone:     types.StringValue("phone"),
		AccessNotes:      types.StringValue("notes"),
		GateCode:         types.StringValue("gate"),
		PowerFeed:        types.StringValue("power"),
		Landlord:         types.StringValue("landlord"),
		CircuitID:        types.StringValue("circuit"),
		DisplayOrder:     types.Int64Value(3),
		SNMPCommunity:    types.StringValue("community"),
		SNMPVersion:      types.StringValue("2c"),
		SNMPPort:         types.Int64Value(161),
		SNMPTransport:    types.StringValue("udp"),
		AgentTokenID:     types.StringValue("agent"),
		ParentSiteID:     types.StringValue("parent"),
		OrganizationID:   types.StringValue("org"),
		SNMPCommunitySet: types.BoolValue(true),
		InsertedAt:       types.StringValue("inserted"),
	}

	site := buildSiteFromModel(model)
	if site.Description == nil || site.Location == nil || site.Address == nil || site.Latitude == nil ||
		site.Longitude == nil || site.ContactName == nil || site.ContactPhone == nil || site.AccessNotes == nil ||
		site.GateCode == nil || site.PowerFeed == nil || site.Landlord == nil || site.CircuitID == nil ||
		site.DisplayOrder == nil || site.SNMPCommunity == nil || site.SNMPVersion == nil || site.SNMPPort == nil ||
		site.SNMPTransport == nil || site.AgentTokenID == nil || site.ParentSiteID == nil {
		t.Fatalf("rich site model did not populate API struct: %+v", site)
	}

	if got := siteOrganizationID(&Site{}); !got.IsNull() {
		t.Fatalf("empty organization ID should be null")
	}
	if got := siteOrganizationID(&Site{OrganizationID: "org"}); got.ValueString() != "org" {
		t.Fatalf("organization ID = %v", got)
	}
	if siteStringPtr(types.StringNull()) != nil || siteStringPtr(types.StringUnknown()) != nil {
		t.Fatalf("null or unknown site string should produce nil")
	}
	if got := siteStringPtr(types.StringValue("x")); got == nil || *got != "x" {
		t.Fatalf("siteStringPtr value = %v", got)
	}
	if !siteStringState(nil).IsNull() || siteStringState(new("x")).ValueString() != "x" {
		t.Fatalf("siteStringState did not map nil and value")
	}
	if !siteFloat64State(nil).IsNull() || siteFloat64State(new(1.5)).ValueFloat64() != 1.5 {
		t.Fatalf("siteFloat64State did not map nil and value")
	}
	if !siteInt64State(nil).IsNull() || siteInt64State(new(2)).ValueInt64() != 2 {
		t.Fatalf("siteInt64State did not map nil and value")
	}
}

func TestDeviceModelToAPI(t *testing.T) {
	model := &DeviceResourceModel{
		SiteID:               types.StringValue("site"),
		OrganizationID:       types.StringValue("org"),
		Name:                 types.StringValue("device"),
		IPAddress:            types.StringValue("192.0.2.1"),
		Description:          types.StringValue("description"),
		DeviceRole:           types.StringValue("router"),
		MonitoringEnabled:    types.BoolValue(true),
		CheckIntervalSeconds: types.Int64Value(300),
		PingIntervalSeconds:  types.Int64Value(60),
		PurchasedOn:          types.StringValue("2025-01-01"),
		WarrantyExpiresOn:    types.StringValue("2027-01-01"),
		EOLOn:                types.StringValue("2028-01-01"),
		SNMPEnabled:          types.BoolValue(true),
		SNMPVersion:          types.StringValue("3"),
		SNMPPort:             types.Int64Value(161),
		SNMPTransport:        types.StringValue("tcp"),
		SNMPCommunity:        types.StringValue("community"),
		SNMPv3SecurityLevel:  types.StringValue("authPriv"),
		SNMPv3Username:       types.StringValue("user"),
		SNMPv3AuthProtocol:   types.StringValue("SHA"),
		SNMPv3AuthPassword:   types.StringValue("authpass"),
		SNMPv3PrivProtocol:   types.StringValue("AES"),
		SNMPv3PrivPassword:   types.StringValue("privpass"),
	}

	device := model.toAPI()
	if device.SiteID == nil || device.OrganizationID == nil || device.Name == nil || device.Description == nil ||
		device.DeviceRole == nil || device.MonitoringEnabled == nil || device.CheckIntervalSeconds == nil ||
		device.PingIntervalSeconds == nil || device.PurchasedOn == nil || device.WarrantyExpiresOn == nil ||
		device.EOLOn == nil || device.SNMPEnabled == nil || device.SNMPVersion == nil || device.SNMPPort == nil ||
		device.SNMPTransport == nil || device.SNMPCommunity == nil || device.SNMPv3SecurityLevel == nil ||
		device.SNMPv3Username == nil || device.SNMPv3AuthProtocol == nil || device.SNMPv3AuthPassword == nil ||
		device.SNMPv3PrivProtocol == nil || device.SNMPv3PrivPassword == nil {
		t.Fatalf("rich device model did not populate API struct: %+v", device)
	}

	if deviceStringPtr(types.StringNull()) != nil || deviceStringPtr(types.StringUnknown()) != nil {
		t.Fatalf("null or unknown device string should produce nil")
	}
	if got := deviceStringPtr(types.StringValue("x")); got == nil || *got != "x" {
		t.Fatalf("deviceStringPtr value = %v", got)
	}
	if !deviceStringOrNull(nil).IsNull() || deviceStringOrNull(new("x")).ValueString() != "x" {
		t.Fatalf("deviceStringOrNull did not map nil and value")
	}
	if !deviceInt64OrNull(nil).IsNull() || deviceInt64OrNull(new(3)).ValueInt64() != 3 {
		t.Fatalf("deviceInt64OrNull did not map nil and value")
	}
}

func TestOrganizationHelpers(t *testing.T) {
	model := &OrganizationResourceModel{
		UseSites:                  types.BoolValue(true),
		Name:                      types.StringValue("org"),
		SNMPCommunity:             types.StringValue("community"),
		SNMPVersion:               types.StringValue("3"),
		SNMPPort:                  types.Int64Value(161),
		SNMPTransport:             types.StringValue("tcp"),
		SNMPv3SecurityLevel:       types.StringValue("authPriv"),
		SNMPv3Username:            types.StringValue("user"),
		SNMPv3AuthProtocol:        types.StringValue("SHA"),
		SNMPv3AuthPassword:        types.StringValue("authpass"),
		SNMPv3PrivProtocol:        types.StringValue("AES"),
		SNMPv3PrivPassword:        types.StringValue("privpass"),
		MikrotikEnabled:           types.BoolValue(true),
		MikrotikUsername:          types.StringValue("mikrotik"),
		MikrotikPassword:          types.StringValue("password"),
		MikrotikPort:              types.Int64Value(8729),
		MikrotikSSHPort:           types.Int64Value(22),
		MikrotikUseSSL:            types.BoolValue(true),
		DefaultAgentTokenID:       types.StringValue("agent"),
		WeatherUnits:              types.StringValue("metric"),
		TemperatureUnits:          types.StringValue("celsius"),
		AlertRouting:              types.StringValue("builtin"),
		DefaultEscalationPolicyID: types.StringValue("policy"),
	}

	org := buildOrganizationFromModel(model)
	if org.Name != "org" || org.SnmpCommunity != "community" || org.SNMPVersion == nil || org.SNMPPort == nil ||
		org.SNMPTransport == nil || org.SNMPv3SecurityLevel == nil || org.SNMPv3Username == nil ||
		org.SNMPv3AuthProtocol == nil || org.SNMPv3AuthPassword == nil || org.SNMPv3PrivProtocol == nil ||
		org.SNMPv3PrivPassword == nil || org.MikrotikEnabled == nil || org.MikrotikUsername == nil ||
		org.MikrotikPassword == nil || org.MikrotikPort == nil || org.MikrotikSSHPort == nil ||
		org.MikrotikUseSSL == nil || org.DefaultAgentTokenID == nil || org.WeatherUnits == nil ||
		org.TemperatureUnits == nil || org.AlertRouting == nil || org.DefaultEscalationPolicyID == nil {
		t.Fatalf("rich organization model did not populate API struct: %+v", org)
	}

	if got := orgStringPtr(types.StringValue("x")); got == nil || *got != "x" {
		t.Fatalf("orgStringPtr known value = %v", got)
	}
	if got := orgIntPtr(types.Int64Value(4)); got == nil || *got != 4 {
		t.Fatalf("orgIntPtr known value = %v", got)
	}
	if got := orgBoolPtr(types.BoolValue(true)); got == nil || !*got {
		t.Fatalf("orgBoolPtr known value = %v", got)
	}

	if got := orgResolveString(types.StringValue("planned"), new("api"), true); got.ValueString() != "planned" {
		t.Fatalf("authoritative planned string = %v", got)
	}
	if got := orgResolveInt64(types.Int64Value(1), new(2), true); got.ValueInt64() != 1 {
		t.Fatalf("authoritative planned int = %v", got)
	}
	if got := orgResolveBool(types.BoolValue(false), new(true), true); got.ValueBool() {
		t.Fatalf("authoritative planned bool = %v", got)
	}
}

func TestMaintenanceWindowApplyFillsMissingTimes(t *testing.T) {
	data := &MaintenanceWindowResourceModel{
		StartsAt: types.StringNull(),
		EndsAt:   types.StringUnknown(),
	}
	window := &MaintenanceWindowAPI{StartsAt: "start", EndsAt: "end"}

	applyMaintenanceWindowToModel(data, window)
	if data.StartsAt.ValueString() != "start" || data.EndsAt.ValueString() != "end" {
		t.Fatalf("window times were not adopted: %v %v", data.StartsAt, data.EndsAt)
	}
}

func TestCheckBuildConfig(t *testing.T) {
	headers := testStringMap(t, map[string]string{"x-test": "yes"})

	tests := []struct {
		name      string
		checkType string
		configure func(*CheckResourceModel)
		wantKeys  []string
	}{
		{
			name:      "http",
			checkType: "http",
			configure: func(m *CheckResourceModel) {
				m.URL = types.StringValue("https://example.com")
				m.Method = types.StringValue("POST")
				m.ExpectedStatus = types.Int64Value(201)
				m.VerifySSL = types.BoolValue(false)
				m.FollowRedirects = types.BoolValue(false)
				m.ContentMatch = types.StringValue("ok")
				m.RequestHeaders = headers
				m.RequestBody = types.StringValue("body")
			},
			wantKeys: []string{"url", "method", "expected_status", "verify_ssl", "follow_redirects", "regex", "headers", "body"},
		},
		{
			name:      "tcp",
			checkType: "tcp",
			configure: func(m *CheckResourceModel) {
				m.Host = types.StringValue("example.com")
				m.Port = types.Int64Value(443)
				m.SendString = types.StringValue("send")
				m.ExpectString = types.StringValue("expect")
			},
			wantKeys: []string{"host", "port", "send", "expect"},
		},
		{
			name:      "dns",
			checkType: "dns",
			configure: func(m *CheckResourceModel) {
				m.Hostname = types.StringValue("example.com")
				m.RecordType = types.StringValue("A")
				m.DNSServer = types.StringValue("192.0.2.1")
				m.ExpectedResult = types.StringValue("192.0.2.2")
			},
			wantKeys: []string{"hostname", "record_type", "server", "expected"},
		},
		{
			name:      "ping",
			checkType: "ping",
			configure: func(m *CheckResourceModel) {
				m.Host = types.StringValue("example.com")
				m.PingCount = types.Int64Value(4)
				m.LossWarningPercent = types.Float64Value(10)
				m.LatencyWarningMs = types.Float64Value(20)
				m.LatencyCriticalMs = types.Float64Value(30)
			},
			wantKeys: []string{"host", "count", "loss_warning_percent", "latency_warning_ms", "latency_critical_ms"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			model := CheckResourceModel{
				CheckType:      types.StringValue(tt.checkType),
				RequestHeaders: types.MapNull(types.StringType),
			}
			tt.configure(&model)
			config := buildConfig(model)
			for _, key := range tt.wantKeys {
				if _, ok := config[key]; !ok {
					t.Fatalf("config missing %s: %#v", key, config)
				}
			}
		})
	}
}

func TestCheckUnpackConfig(t *testing.T) {
	t.Run("nil config", func(t *testing.T) {
		data := &CheckResourceModel{}
		unpackConfig(nil, "http", data)
	})

	configs := map[string]map[string]any{
		"http": {
			"url": "https://example.com", "method": "POST", "expected_status": float64(201),
			"verify_ssl": false, "follow_redirects": false, "regex": "ok",
			"headers": map[string]any{"x-test": "yes"}, "body": "body",
		},
		"tcp": {
			"host": "example.com", "port": float64(443), "send": "send", "expect": "expect",
		},
		"dns": {
			"hostname": "example.com", "server": "192.0.2.1", "record_type": "A", "expected": "192.0.2.2",
		},
		"ping": {
			"host": "example.com", "count": float64(4), "loss_warning_percent": float64(10),
			"latency_warning_ms": float64(20), "latency_critical_ms": float64(30),
		},
	}

	for checkType, config := range configs {
		t.Run(checkType, func(t *testing.T) {
			data := &CheckResourceModel{}
			unpackConfig(config, checkType, data)
		})
	}
}

func TestCheckConfigNumberConverters(t *testing.T) {
	for key, value := range map[string]any{
		"float64": float64(1), "float32": float32(2), "int": 3, "int64": int64(4), "bad": "x",
	} {
		config := map[string]any{key: value}
		_, floatOK := configFloat(config, key)
		_, intOK := configInt(config, key)
		if key == "bad" && (floatOK || intOK) {
			t.Fatalf("bad value should not convert")
		}
		if key != "bad" && key != "float32" && !intOK {
			t.Fatalf("%s should convert to int", key)
		}
		if key != "bad" && !floatOK {
			t.Fatalf("%s should convert to float", key)
		}
	}
	if _, ok := configInt(map[string]any{}, "missing"); ok {
		t.Fatalf("missing key should not convert")
	}
}

func TestIntegrationHelpers(t *testing.T) {
	ctx := context.Background()
	config := testBoolMap(t, map[string]bool{"write_back_notes": true})
	model := &IntegrationResourceModel{
		ProviderType:        types.StringValue("sonar"),
		Enabled:             types.BoolValue(true),
		SyncIntervalMinutes: types.Int64Value(30),
		APIKey:              types.StringValue("key"),
		APISecret:           types.StringValue("secret"),
		APIToken:            types.StringValue("token"),
		ClientID:            types.StringValue("client-id"),
		ClientSecret:        types.StringValue("client-secret"),
		APIURL:              types.StringValue("https://api.example.com"),
		InstanceURL:         types.StringValue("https://instance.example.com"),
		WebhookToken:        types.StringValue("webhook-token"),
		WebhookKey:          types.StringValue("webhook-key"),
		Config:              config,
	}
	var diags diag.Diagnostics

	integration := buildIntegrationFromModel(ctx, model, &diags)
	if diags.HasError() {
		t.Fatalf("build integration diagnostics: %v", diags)
	}
	if integration.APIKey == nil || integration.APISecret == nil || integration.APIToken == nil ||
		integration.ClientID == nil || integration.ClientSecret == nil || integration.APIURL == nil ||
		integration.InstanceURL == nil || integration.WebhookToken == nil || integration.WebhookKey == nil ||
		!integration.Config["write_back_notes"] {
		t.Fatalf("rich integration model did not populate request: %+v", integration)
	}

	prior := &IntegrationResourceModel{
		APIKey: types.StringValue("old"),
		Config: testBoolMap(t, map[string]bool{"write_back_notes": true, "vendor_credit": true}),
	}
	plan := &IntegrationResourceModel{
		APIKey: types.StringNull(),
		Config: testBoolMap(t, map[string]bool{"write_back_notes": true}),
	}
	integration = integrationWithCredentials{Config: map[string]bool{"write_back_notes": true}}
	applyIntegrationRemovals(ctx, prior, plan, &integration, &diags)
	if diags.HasError() {
		t.Fatalf("apply removals diagnostics: %v", diags)
	}
	if len(integration.Clear) != 1 || integration.Clear[0] != "api_key" {
		t.Fatalf("removed credential not cleared: %#v", integration.Clear)
	}
	if value, ok := integration.Config["vendor_credit"]; !ok || value {
		t.Fatalf("removed config switch should be false: %#v", integration.Config)
	}

	integration = integrationWithCredentials{}
	applyIntegrationRemovals(ctx, &IntegrationResourceModel{Config: types.MapNull(types.BoolType)}, plan, &integration, &diags)
	if len(integration.Config) != 0 {
		t.Fatalf("null prior config should return early: %#v", integration.Config)
	}

	integration = integrationWithCredentials{}
	planWithoutConfig := &IntegrationResourceModel{Config: types.MapNull(types.BoolType)}
	applyIntegrationRemovals(ctx, prior, planWithoutConfig, &integration, &diags)
	if value, ok := integration.Config["write_back_notes"]; !ok || value {
		t.Fatalf("removal should create config and false switch: %#v", integration.Config)
	}
}

func TestWebhookEndpointHelpers(t *testing.T) {
	ctx := context.Background()
	model := &WebhookEndpointResourceModel{
		URL:       types.StringValue("https://example.com/hook"),
		Events:    testStringList(t, "alert.triggered"),
		Name:      types.StringValue("hook"),
		Secret:    types.StringValue("secret"),
		Active:    types.BoolValue(false),
		CreatedAt: types.StringValue("created"),
	}

	endpoint, diags := buildWebhookEndpointFromModel(ctx, model)
	if diags.HasError() {
		t.Fatalf("build webhook diagnostics: %v", diags)
	}
	if endpoint.Name == nil || endpoint.Secret == nil || endpoint.Active == nil || len(endpoint.Events) != 1 {
		t.Fatalf("rich webhook model did not populate endpoint: %+v", endpoint)
	}

	data := &WebhookEndpointResourceModel{Secret: types.StringValue("configured")}
	setWebhookEndpointSecret(data, &WebhookEndpoint{Secret: new("server")})
	if data.Secret.ValueString() != "configured" {
		t.Fatalf("configured secret should be authoritative: %v", data.Secret)
	}

	if got := webhookEndpointActive(&WebhookEndpoint{}); !got.ValueBool() {
		t.Fatalf("missing active flag should default true")
	}
	if got := webhookEndpointActive(&WebhookEndpoint{Active: new(false)}); got.ValueBool() {
		t.Fatalf("active false = %v", got)
	}

	if events := webhookEndpointEvents(&WebhookEndpoint{}); !events.IsNull() {
		t.Fatalf("nil events should produce null list: %v", events)
	}
	if events := webhookEndpointEvents(&WebhookEndpoint{Events: []string{"alert.triggered"}}); len(events.Elements()) != 1 {
		t.Fatalf("events should convert: %v", events)
	}
}
