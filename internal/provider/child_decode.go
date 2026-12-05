package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/matsuzj/terraform-provider-backlog/internal/client"
)

// Backlog returns different JSON types for min and max depending on the field
// type. Decode each attribute using the schema for that particular resource.
type childDecoder struct {
	object client.ChildObject
	err    error
}

func childValue[T any](d *childDecoder, key string, required bool) *T {
	if d.err != nil {
		return nil
	}
	var value *T
	raw := d.object[key]
	if raw != nil {
		if err := json.Unmarshal(raw, &value); err != nil {
			d.err = fmt.Errorf("invalid Backlog field %s: %w", key, err)
			return nil
		}
	}
	if required && value == nil {
		d.err = fmt.Errorf("missing Backlog field %s", key)
	}
	return value
}
func (d *childDecoder) date(key string) types.String {
	value := childValue[string](d, key, false)
	if value != nil && len(*value) > 10 {
		day, err := time.Parse(time.RFC3339, *value)
		if err != nil {
			d.err = err
			return types.StringNull()
		}
		return types.StringValue(day.Format(time.DateOnly))
	}
	return types.StringPointerValue(value)
}
func (d *childDecoder) ids(ctx context.Context, key string) types.Set {
	ids := childValue[[]int64](d, key, false)
	if ids == nil {
		return types.SetNull(types.Int64Type)
	}
	set, diags := types.SetValueFrom(ctx, types.Int64Type, *ids)
	if diags.HasError() {
		d.err = fmt.Errorf("invalid Backlog ID set %s", key)
	}
	return set
}
func (d *childDecoder) itemNames(ctx context.Context) types.List {
	items := childValue[[]struct{ Name string }](d, "items", false)
	if items == nil {
		return types.ListNull(types.StringType)
	}
	names := make([]string, len(*items))
	for i, item := range *items {
		names[i] = item.Name
	}
	list, diags := types.ListValueFrom(ctx, types.StringType, names)
	if diags.HasError() {
		d.err = fmt.Errorf("invalid Backlog item names")
	}
	return list
}
