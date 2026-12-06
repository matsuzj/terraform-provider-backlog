package provider

import (
	"context"
	"sort"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
)

func TestProviderSchemaDescriptions(t *testing.T) {
	server := providerserver.NewProtocol6(New("test")())()
	resp, err := server.GetProviderSchema(context.Background(), &tfprotov6.GetProviderSchemaRequest{})
	if err != nil {
		t.Fatalf("GetProviderSchema returned error: %v", err)
	}
	for _, d := range resp.Diagnostics {
		t.Errorf("GetProviderSchema diagnostic: %s: %s", d.Summary, d.Detail)
	}
	if got := len(resp.ResourceSchemas); got != 11 {
		t.Errorf("expected 11 resources, got %d", got)
	}
	if got := len(resp.DataSourceSchemas); got != 15 {
		t.Errorf("expected 15 data sources, got %d", got)
	}

	var missing []string
	missing = append(missing, missingDescriptions("provider", resp.Provider.Block)...)
	for name, s := range resp.ResourceSchemas {
		missing = append(missing, missingDescriptions("resource "+name, s.Block)...)
	}
	for name, s := range resp.DataSourceSchemas {
		missing = append(missing, missingDescriptions("data source "+name, s.Block)...)
	}
	sort.Strings(missing)
	for _, m := range missing {
		t.Errorf("missing description: %s", m)
	}
}

func missingDescriptions(path string, block *tfprotov6.SchemaBlock) []string {
	var missing []string
	if block.Description == "" {
		missing = append(missing, path)
	}
	for _, a := range block.Attributes {
		missing = append(missing, missingAttributeDescriptions(path+"."+a.Name, a)...)
	}
	for _, b := range block.BlockTypes {
		missing = append(missing, missingDescriptions(path+"."+b.TypeName, b.Block)...)
	}
	return missing
}

func missingAttributeDescriptions(path string, attr *tfprotov6.SchemaAttribute) []string {
	var missing []string
	if attr.Description == "" {
		missing = append(missing, path)
	}
	if attr.NestedType != nil {
		for _, a := range attr.NestedType.Attributes {
			missing = append(missing, missingAttributeDescriptions(path+"."+a.Name, a)...)
		}
	}
	return missing
}
