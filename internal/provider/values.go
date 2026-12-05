package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Conversions between Terraform values and the pointer fields of API
// structs. A nil pointer is omitted from request bodies (`omitempty`), so a
// null or unknown plan value never overwrites what the server holds.

func stringPtr(v types.String) *string {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}
	s := v.ValueString()
	return &s
}

func intPtr(v types.Int64) *int {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}
	i := int(v.ValueInt64())
	return &i
}

func boolPtr(v types.Bool) *bool {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}
	b := v.ValueBool()
	return &b
}

func float64Ptr(v types.Float64) *float64 {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}
	f := v.ValueFloat64()
	return &f
}

func stringValue(p *string) types.String {
	if p == nil {
		return types.StringNull()
	}
	return types.StringValue(*p)
}

func intValue(p *int) types.Int64 {
	if p == nil {
		return types.Int64Null()
	}
	return types.Int64Value(int64(*p))
}

func boolValue(p *bool) types.Bool {
	if p == nil {
		return types.BoolNull()
	}
	return types.BoolValue(*p)
}

// computedString returns the API value when present. Otherwise it keeps the
// current value, resolving an unknown plan value to null so state is always
// known after apply.
func computedString(current types.String, p *string) types.String {
	if p != nil {
		return types.StringValue(*p)
	}
	if current.IsUnknown() {
		return types.StringNull()
	}
	return current
}

// computedInt is computedString for integers.
func computedInt(current types.Int64, p *int) types.Int64 {
	if p != nil {
		return types.Int64Value(int64(*p))
	}
	if current.IsUnknown() {
		return types.Int64Null()
	}
	return current
}

// computedBool is computedString for booleans.
func computedBool(current types.Bool, p *bool) types.Bool {
	if p != nil {
		return types.BoolValue(*p)
	}
	if current.IsUnknown() {
		return types.BoolNull()
	}
	return current
}

// stringSlicePtr reads a set of strings from the plan. It returns nil for a
// null or unknown value, so the field is omitted from the request. An empty
// set becomes a pointer to an empty slice, which serializes as `[]` and
// clears the field on the server.
func stringSlicePtr(ctx context.Context, v types.Set, diags *diag.Diagnostics) *[]string {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}
	out := []string{}
	diags.Append(v.ElementsAs(ctx, &out, false)...)
	return &out
}

// stringSetValue converts an API string array to a Terraform set. A nil
// slice becomes an empty set, matching the server's `[]` default.
func stringSetValue(ctx context.Context, items []string, diags *diag.Diagnostics) types.Set {
	if items == nil {
		items = []string{}
	}
	set, d := types.SetValueFrom(ctx, types.StringType, items)
	diags.Append(d...)
	return set
}
