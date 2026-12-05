package provider

import (
	"context"
	"encoding/json"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/matsuzj/terraform-provider-backlog/internal/client"
	"testing"
)

func TestCustomFieldTypes(t *testing.T) {
	for _, tc := range []struct{ name, payload, key, want string }{
		{"text", `{"id":2,"typeId":1,"name":"Text"}`, "name", "Text"},
		{"sentence", `{"id":2,"typeId":2,"name":"Details"}`, "name", "Details"},
		{"number", `{"id":2,"typeId":3,"name":"Weight","min":0.25,"max":8,"unit":"kg"}`, "min", "0.25"},
		{"date", `{"id":2,"typeId":4,"name":"Day","min":"2027-05-02T00:00:00Z","initialShift":3}`, "min", "2027-05-02"},
		{"single", `{"id":2,"typeId":5,"name":"Single","items":[{"id":4,"name":"one"}]}`, "items[]", "one"},
		{"multiple", `{"id":2,"typeId":6,"name":"Multiple","allowAddItem":false}`, "allowAddItem", "false"},
		{"checkbox", `{"id":2,"typeId":7,"name":"Checkbox","items":[{"id":5,"name":"two"}]}`, "items[]", "two"},
		{"radio", `{"id":2,"typeId":8,"name":"Radio","allowInput":true}`, "allowInput", "true"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var obj client.ChildObject
			if err := json.Unmarshal([]byte(tc.payload), &obj); err != nil {
				t.Fatal(err)
			}
			m := customFieldModel{}
			ctx := context.Background()
			if err := m.load(ctx, obj); err != nil {
				t.Fatal(err)
			}
			f, d := m.form(ctx, false)
			if d.HasError() || f.Has("typeId") || f.Get(tc.key) != tc.want {
				t.Fatalf("bad update form %v (%v)", f, d)
			}
		})
	}
	m := customFieldModel{TypeID: types.Int64Value(1), NumberMin: types.Float64Value(2)}
	if _, d := m.form(context.Background(), true); !d.HasError() {
		t.Error("accepted numeric option on text field")
	}
}
