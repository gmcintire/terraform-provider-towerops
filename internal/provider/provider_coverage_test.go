package provider

import (
	"context"
	"testing"

	frameworkprovider "github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func testProviderConfig(t *testing.T, tokenValue, apiURLValue any) tfsdk.Config {
	t.Helper()
	ctx := context.Background()
	p := New("test")()
	var schemaResp frameworkprovider.SchemaResponse
	p.Schema(ctx, frameworkprovider.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("provider schema diagnostics: %v", schemaResp.Diagnostics)
	}

	objectType := tftypes.Object{AttributeTypes: map[string]tftypes.Type{
		"token":   tftypes.String,
		"api_url": tftypes.String,
	}}
	raw := tftypes.NewValue(objectType, map[string]tftypes.Value{
		"token":   tftypes.NewValue(tftypes.String, tokenValue),
		"api_url": tftypes.NewValue(tftypes.String, apiURLValue),
	})
	return tfsdk.Config{Raw: raw, Schema: schemaResp.Schema}
}

func TestProviderConstructionAndRegistration(t *testing.T) {
	ctx := context.Background()
	factory := New("test-version")
	p := factory()
	if p == nil {
		t.Fatalf("provider factory returned nil")
	}

	metadataResp := &frameworkprovider.MetadataResponse{}
	p.Metadata(ctx, frameworkprovider.MetadataRequest{}, metadataResp)
	if metadataResp.TypeName != "towerops" || metadataResp.Version != "test-version" {
		t.Fatalf("unexpected provider metadata: %+v", metadataResp)
	}

	schemaResp := &frameworkprovider.SchemaResponse{}
	p.Schema(ctx, frameworkprovider.SchemaRequest{}, schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("provider schema diagnostics: %v", schemaResp.Diagnostics)
	}
	if schemaResp.Schema.Attributes["token"] == nil || schemaResp.Schema.Attributes["api_url"] == nil {
		t.Fatalf("provider schema missing expected attributes")
	}

	resources := p.Resources(ctx)
	if len(resources) != 10 {
		t.Fatalf("expected 10 resources, got %d", len(resources))
	}
	for i, resourceFactory := range resources {
		if resourceFactory() == nil {
			t.Fatalf("resource factory %d returned nil", i)
		}
	}
	if dataSources := p.DataSources(ctx); len(dataSources) != 0 {
		t.Fatalf("expected no data sources, got %d", len(dataSources))
	}
}

func TestProviderConfigure(t *testing.T) {
	ctx := context.Background()

	t.Run("valid configuration", func(t *testing.T) {
		p := New("test")()
		resp := &frameworkprovider.ConfigureResponse{}
		p.Configure(ctx, frameworkprovider.ConfigureRequest{Config: testProviderConfig(t, "token", "https://api.example.com")}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("unexpected configure diagnostics: %v", resp.Diagnostics)
		}
		client, ok := resp.ResourceData.(*Client)
		if !ok || client == nil || resp.DataSourceData != client {
			t.Fatalf("configure did not share client: %#v %#v", resp.ResourceData, resp.DataSourceData)
		}
	})

	t.Run("invalid config value", func(t *testing.T) {
		p := New("test")()
		resp := &frameworkprovider.ConfigureResponse{}
		config := testProviderConfig(t, "token", nil)
		config.Raw = tftypes.NewValue(tftypes.String, "not an object")
		p.Configure(ctx, frameworkprovider.ConfigureRequest{Config: config}, resp)
		if !resp.Diagnostics.HasError() {
			t.Fatalf("expected invalid config diagnostics")
		}
	})

	t.Run("unknown token", func(t *testing.T) {
		p := New("test")()
		resp := &frameworkprovider.ConfigureResponse{}
		p.Configure(ctx, frameworkprovider.ConfigureRequest{Config: testProviderConfig(t, tftypes.UnknownValue, nil)}, resp)
		if !resp.Diagnostics.HasError() {
			t.Fatalf("expected unknown token diagnostics")
		}
	})

	t.Run("null token", func(t *testing.T) {
		p := New("test")()
		resp := &frameworkprovider.ConfigureResponse{}
		p.Configure(ctx, frameworkprovider.ConfigureRequest{Config: testProviderConfig(t, nil, nil)}, resp)
		if !resp.Diagnostics.HasError() {
			t.Fatalf("expected null token diagnostics")
		}
	})

	t.Run("empty token", func(t *testing.T) {
		p := New("test")()
		resp := &frameworkprovider.ConfigureResponse{}
		p.Configure(ctx, frameworkprovider.ConfigureRequest{Config: testProviderConfig(t, "", nil)}, resp)
		if !resp.Diagnostics.HasError() {
			t.Fatalf("expected empty token diagnostics")
		}
	})
}
