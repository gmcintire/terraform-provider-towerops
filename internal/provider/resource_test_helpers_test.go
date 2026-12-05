package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
)

func testResourceSchema(t *testing.T, r resource.Resource) resource.SchemaResponse {
	t.Helper()

	var resp resource.SchemaResponse
	r.Schema(context.Background(), resource.SchemaRequest{}, &resp)
	return resp
}

func testPlanFor(t *testing.T, r resource.Resource, model any) tfsdk.Plan {
	t.Helper()

	schemaResp := testResourceSchema(t, r)
	plan := tfsdk.Plan{Schema: schemaResp.Schema}
	if diags := plan.Set(context.Background(), model); diags.HasError() {
		t.Fatalf("set plan: %v", diags)
	}
	return plan
}

func testStateFor(t *testing.T, r resource.Resource, model any) tfsdk.State {
	t.Helper()

	schemaResp := testResourceSchema(t, r)
	state := tfsdk.State{Schema: schemaResp.Schema}
	if diags := state.Set(context.Background(), model); diags.HasError() {
		t.Fatalf("set state: %v", diags)
	}
	return state
}

func TestResourceTestHelpers_zeroPlanHasError(t *testing.T) {
	r := NewScheduleResource()
	schemaResp := testResourceSchema(t, r)
	plan := tfsdk.Plan{Schema: schemaResp.Schema}

	var data ScheduleResourceModel
	diags := plan.Get(context.Background(), &data)
	if !diags.HasError() {
		t.Fatalf("expected zero plan to produce diagnostics")
	}
}
