package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	frameworkprovider "github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func TestSchemasValidate(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	providerUnderTest := &xataProvider{version: "test"}
	var providerResponse frameworkprovider.SchemaResponse
	providerUnderTest.Schema(ctx, frameworkprovider.SchemaRequest{}, &providerResponse)
	assertNoDiagnosticErrors(t, providerResponse.Schema.ValidateImplementation(ctx))

	resources := map[string]resource.Resource{
		"project":              NewProjectResource(),
		"branch":               NewBranchResource(),
		"organization_api_key": NewOrganizationAPIKeyResource(),
	}
	for name, providerResource := range resources {
		name, providerResource := name, providerResource
		t.Run("resource_"+name, func(t *testing.T) {
			t.Parallel()
			var response resource.SchemaResponse
			providerResource.Schema(ctx, resource.SchemaRequest{}, &response)
			assertNoDiagnosticErrors(t, response.Schema.ValidateImplementation(ctx))
		})
	}

	dataSources := map[string]datasource.DataSource{
		"organization":       NewOrganizationDataSource(),
		"project":            NewProjectDataSource(),
		"branch":             NewBranchDataSource(),
		"branch_credentials": NewBranchCredentialsDataSource(),
		"regions":            NewRegionsDataSource(),
		"instance_types":     NewInstanceTypesDataSource(),
		"images":             NewImagesDataSource(),
	}
	for name, providerDataSource := range dataSources {
		name, providerDataSource := name, providerDataSource
		t.Run("data_source_"+name, func(t *testing.T) {
			t.Parallel()
			var response datasource.SchemaResponse
			providerDataSource.Schema(ctx, datasource.SchemaRequest{}, &response)
			assertNoDiagnosticErrors(t, response.Schema.ValidateImplementation(ctx))
		})
	}
}

func assertNoDiagnosticErrors(t *testing.T, diagnostics diag.Diagnostics) {
	t.Helper()
	if diagnostics.HasError() {
		t.Fatalf("schema validation failed: %v", diagnostics.Errors())
	}
}
