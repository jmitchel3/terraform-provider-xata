package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/jmitchel3/terraform-provider-xata/internal/client"
)

var (
	_ datasource.DataSource              = &branchCredentialsDataSource{}
	_ datasource.DataSourceWithConfigure = &branchCredentialsDataSource{}
)

type branchCredentialsDataSource struct{ client *client.Client }

type branchCredentialsDataSourceModel struct {
	OrganizationID   types.String `tfsdk:"organization_id"`
	ProjectID        types.String `tfsdk:"project_id"`
	BranchID         types.String `tfsdk:"branch_id"`
	Username         types.String `tfsdk:"username"`
	Password         types.String `tfsdk:"password"`
	Hostname         types.String `tfsdk:"hostname"`
	Port             types.Int64  `tfsdk:"port"`
	Database         types.String `tfsdk:"database"`
	ConnectionString types.String `tfsdk:"connection_string"`
}

func NewBranchCredentialsDataSource() datasource.DataSource { return &branchCredentialsDataSource{} }

func (d *branchCredentialsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_branch_credentials"
}

func (d *branchCredentialsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Retrieves sensitive PostgreSQL connection credentials for a Xata branch. These values are stored in Terraform state.",
		Attributes: map[string]schema.Attribute{
			"organization_id": schema.StringAttribute{Required: true, MarkdownDescription: "Organization ID."},
			"project_id":      schema.StringAttribute{Required: true, MarkdownDescription: "Project ID."},
			"branch_id":       schema.StringAttribute{Required: true, MarkdownDescription: "Branch ID."},
			"username":        schema.StringAttribute{Optional: true, Computed: true, MarkdownDescription: "Database username. Defaults to `xata`."},
			"password":        schema.StringAttribute{Computed: true, Sensitive: true, MarkdownDescription: "Database password."},
			"hostname":        schema.StringAttribute{Computed: true, MarkdownDescription: "Database hostname."},
			"port":            schema.Int64Attribute{Computed: true, MarkdownDescription: "Database port."},
			"database":        schema.StringAttribute{Computed: true, MarkdownDescription: "Database name."},
			"connection_string": schema.StringAttribute{
				Computed: true, Sensitive: true,
				MarkdownDescription: "PostgreSQL connection string. Xata does not append an `sslmode`; configure TLS according to the client and environment.",
			},
		},
	}
}

func (d *branchCredentialsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = dataSourceClient(req.ProviderData, &resp.Diagnostics)
}

func (d *branchCredentialsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config branchCredentialsDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	username := config.Username.ValueString()
	if username == "" {
		username = "xata"
	}
	credentials, err := d.client.GetBranchCredentials(
		ctx,
		config.OrganizationID.ValueString(),
		config.ProjectID.ValueString(),
		config.BranchID.ValueString(),
		username,
	)
	if err != nil {
		resp.Diagnostics.AddError("Unable to retrieve Xata branch credentials", err.Error())
		return
	}
	config.Username = types.StringValue(credentials.Username)
	config.Password = types.StringValue(credentials.Password)
	config.Hostname = types.StringValue(credentials.Hostname)
	config.Port = types.Int64Value(credentials.Port)
	config.Database = types.StringValue(credentials.Database)
	config.ConnectionString = types.StringValue(credentials.ConnectionString)
	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
