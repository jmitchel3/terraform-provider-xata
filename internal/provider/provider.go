package provider

import (
	"context"
	"fmt"
	"os"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	providerschema "github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/jmitchel3/terraform-provider-xata/internal/client"
)

var _ provider.Provider = &xataProvider{}

type xataProvider struct {
	version string
}

type providerModel struct {
	Token    types.String `tfsdk:"token"`
	Endpoint types.String `tfsdk:"endpoint"`
}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &xataProvider{version: version}
	}
}

func (p *xataProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "xata"
	resp.Version = p.version
}

func (p *xataProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = providerschema.Schema{
		MarkdownDescription: "The Xata provider manages organizations, projects, PostgreSQL branches, and API keys through the Xata control-plane API.",
		Attributes: map[string]providerschema.Attribute{
			"token": providerschema.StringAttribute{
				MarkdownDescription: "Xata API key. May also be set with the `XATA_API_KEY` environment variable.",
				Optional:            true,
				Sensitive:           true,
			},
			"endpoint": providerschema.StringAttribute{
				MarkdownDescription: "Xata API endpoint. May also be set with `XATA_API_ENDPOINT`; defaults to `https://api.xata.tech`.",
				Optional:            true,
			},
		},
	}
}

func (p *xataProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var config providerModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if config.Token.IsUnknown() || config.Endpoint.IsUnknown() {
		return
	}

	token := config.Token.ValueString()
	if token == "" {
		token = os.Getenv("XATA_API_KEY")
	}
	if token == "" {
		resp.Diagnostics.AddError(
			"Missing Xata API token",
			"Set the provider token argument or the XATA_API_KEY environment variable.",
		)
		return
	}

	endpoint := config.Endpoint.ValueString()
	if endpoint == "" {
		endpoint = os.Getenv("XATA_API_ENDPOINT")
	}
	if endpoint == "" {
		endpoint = client.DefaultBaseURL
	}

	apiClient, err := client.New(token, endpoint, p.version)
	if err != nil {
		resp.Diagnostics.AddError("Unable to configure Xata API client", fmt.Sprintf("%s", err))
		return
	}

	resp.DataSourceData = apiClient
	resp.ResourceData = apiClient
}

func (p *xataProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewProjectResource,
		NewBranchResource,
		NewOrganizationAPIKeyResource,
	}
}

func (p *xataProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewOrganizationDataSource,
		NewProjectDataSource,
		NewBranchDataSource,
		NewBranchCredentialsDataSource,
		NewRegionsDataSource,
		NewInstanceTypesDataSource,
		NewImagesDataSource,
	}
}
