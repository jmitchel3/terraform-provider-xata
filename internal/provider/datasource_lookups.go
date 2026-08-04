package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/jmitchel3/terraform-provider-xata/internal/client"
)

var (
	_ datasource.DataSource              = &organizationDataSource{}
	_ datasource.DataSourceWithConfigure = &organizationDataSource{}
	_ datasource.DataSource              = &projectDataSource{}
	_ datasource.DataSourceWithConfigure = &projectDataSource{}
	_ datasource.DataSource              = &branchDataSource{}
	_ datasource.DataSourceWithConfigure = &branchDataSource{}
)

type organizationDataSource struct{ client *client.Client }

type organizationDataSourceModel struct {
	ID   types.String `tfsdk:"id"`
	Name types.String `tfsdk:"name"`
}

func NewOrganizationDataSource() datasource.DataSource { return &organizationDataSource{} }

func (d *organizationDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_organization"
}

func (d *organizationDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Looks up a Xata organization by ID or exact name.",
		Attributes: map[string]schema.Attribute{
			"id":   schema.StringAttribute{Optional: true, Computed: true, MarkdownDescription: "Organization ID. Set either `id` or `name`."},
			"name": schema.StringAttribute{Optional: true, Computed: true, MarkdownDescription: "Exact organization name. Set either `id` or `name`."},
		},
	}
}

func (d *organizationDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = dataSourceClient(req.ProviderData, &resp.Diagnostics)
}

func (d *organizationDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config organizationDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if terraformStringIsKnown(config.ID) && terraformStringIsKnown(config.Name) {
		resp.Diagnostics.AddError("Conflicting organization selectors", "Set only one of id or name.")
		return
	}

	var organization *client.Organization
	var err error
	if !config.ID.IsNull() && !config.ID.IsUnknown() && config.ID.ValueString() != "" {
		organization, err = d.client.GetOrganization(ctx, config.ID.ValueString())
	} else if !config.Name.IsNull() && !config.Name.IsUnknown() && config.Name.ValueString() != "" {
		var organizations []client.Organization
		organizations, err = d.client.ListOrganizations(ctx)
		if err == nil {
			organization, err = findOrganizationByName(organizations, config.Name.ValueString())
		}
	} else {
		resp.Diagnostics.AddError("Missing organization selector", "Set either id or name.")
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Unable to look up Xata organization", err.Error())
		return
	}
	config.ID = types.StringValue(organization.ID)
	config.Name = types.StringValue(organization.Name)
	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}

type projectDataSource struct{ client *client.Client }

type projectDataSourceModel struct {
	ID                           types.String `tfsdk:"id"`
	OrganizationID               types.String `tfsdk:"organization_id"`
	Name                         types.String `tfsdk:"name"`
	BaseScaleToZeroEnabled       types.Bool   `tfsdk:"base_branch_scale_to_zero_enabled"`
	BaseInactivityPeriodMinutes  types.Int64  `tfsdk:"base_branch_inactivity_period_minutes"`
	ChildScaleToZeroEnabled      types.Bool   `tfsdk:"child_branch_scale_to_zero_enabled"`
	ChildInactivityPeriodMinutes types.Int64  `tfsdk:"child_branch_inactivity_period_minutes"`
	CreatedAt                    types.String `tfsdk:"created_at"`
	UpdatedAt                    types.String `tfsdk:"updated_at"`
}

func NewProjectDataSource() datasource.DataSource { return &projectDataSource{} }

func (d *projectDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_project"
}

func (d *projectDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Looks up a Xata project by ID or exact name.",
		Attributes: map[string]schema.Attribute{
			"id":                                     schema.StringAttribute{Optional: true, Computed: true, MarkdownDescription: "Project ID. Set either `id` or `name`."},
			"organization_id":                        schema.StringAttribute{Required: true, MarkdownDescription: "Organization ID."},
			"name":                                   schema.StringAttribute{Optional: true, Computed: true, MarkdownDescription: "Exact project name. Set either `id` or `name`."},
			"base_branch_scale_to_zero_enabled":      schema.BoolAttribute{Computed: true},
			"base_branch_inactivity_period_minutes":  schema.Int64Attribute{Computed: true},
			"child_branch_scale_to_zero_enabled":     schema.BoolAttribute{Computed: true},
			"child_branch_inactivity_period_minutes": schema.Int64Attribute{Computed: true},
			"created_at":                             schema.StringAttribute{Computed: true},
			"updated_at":                             schema.StringAttribute{Computed: true},
		},
	}
}

func (d *projectDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = dataSourceClient(req.ProviderData, &resp.Diagnostics)
}

func (d *projectDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config projectDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if terraformStringIsKnown(config.ID) && terraformStringIsKnown(config.Name) {
		resp.Diagnostics.AddError("Conflicting project selectors", "Set only one of id or name.")
		return
	}

	var project *client.Project
	var err error
	if !config.ID.IsNull() && !config.ID.IsUnknown() && config.ID.ValueString() != "" {
		project, err = d.client.GetProject(ctx, config.OrganizationID.ValueString(), config.ID.ValueString())
	} else if !config.Name.IsNull() && !config.Name.IsUnknown() && config.Name.ValueString() != "" {
		var projects []client.Project
		projects, err = d.client.ListProjects(ctx, config.OrganizationID.ValueString())
		if err == nil {
			project, err = findProjectByName(projects, config.Name.ValueString())
		}
	} else {
		resp.Diagnostics.AddError("Missing project selector", "Set either id or name.")
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Unable to look up Xata project", err.Error())
		return
	}
	config.ID = types.StringValue(project.ID)
	config.Name = types.StringValue(project.Name)
	config.BaseScaleToZeroEnabled = types.BoolValue(project.Configuration.ScaleToZero.BaseBranches.Enabled)
	config.BaseInactivityPeriodMinutes = types.Int64Value(project.Configuration.ScaleToZero.BaseBranches.InactivityPeriodMinutes)
	config.ChildScaleToZeroEnabled = types.BoolValue(project.Configuration.ScaleToZero.ChildBranches.Enabled)
	config.ChildInactivityPeriodMinutes = types.Int64Value(project.Configuration.ScaleToZero.ChildBranches.InactivityPeriodMinutes)
	config.CreatedAt = types.StringValue(project.CreatedAt)
	config.UpdatedAt = types.StringValue(project.UpdatedAt)
	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}

type branchDataSource struct{ client *client.Client }

func NewBranchDataSource() datasource.DataSource { return &branchDataSource{} }

func (d *branchDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_branch"
}

func (d *branchDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Looks up a Xata branch by ID or exact name.",
		Attributes: map[string]schema.Attribute{
			"id":                                schema.StringAttribute{Optional: true, Computed: true, MarkdownDescription: "Branch ID. Set either `id` or `name`."},
			"organization_id":                   schema.StringAttribute{Required: true, MarkdownDescription: "Organization ID."},
			"project_id":                        schema.StringAttribute{Required: true, MarkdownDescription: "Project ID."},
			"name":                              schema.StringAttribute{Optional: true, Computed: true, MarkdownDescription: "Exact branch name. Set either `id` or `name`."},
			"description":                       schema.StringAttribute{Computed: true},
			"parent_id":                         schema.StringAttribute{Computed: true},
			"region":                            schema.StringAttribute{Computed: true},
			"image":                             schema.StringAttribute{Computed: true},
			"instance_type":                     schema.StringAttribute{Computed: true},
			"replicas":                          schema.Int64Attribute{Computed: true},
			"storage":                           schema.Int64Attribute{Computed: true},
			"scale_to_zero_enabled":             schema.BoolAttribute{Computed: true},
			"scale_to_zero_inactivity_minutes":  schema.Int64Attribute{Computed: true},
			"postgres_configuration_parameters": schema.MapAttribute{Computed: true, ElementType: types.StringType},
			"preload_libraries":                 schema.SetAttribute{Computed: true, ElementType: types.StringType},
			"public_access":                     schema.BoolAttribute{Computed: true},
			"backups_enabled":                   schema.BoolAttribute{Computed: true},
			"status":                            schema.StringAttribute{Computed: true},
			"status_type":                       schema.StringAttribute{Computed: true},
			"instance_count":                    schema.Int64Attribute{Computed: true},
			"instance_ready_count":              schema.Int64Attribute{Computed: true},
			"created_at":                        schema.StringAttribute{Computed: true},
			"updated_at":                        schema.StringAttribute{Computed: true},
		},
	}
}

func (d *branchDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = dataSourceClient(req.ProviderData, &resp.Diagnostics)
}

func (d *branchDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config branchResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if terraformStringIsKnown(config.ID) && terraformStringIsKnown(config.Name) {
		resp.Diagnostics.AddError("Conflicting branch selectors", "Set only one of id or name.")
		return
	}

	var branch *client.Branch
	var err error
	if !config.ID.IsNull() && !config.ID.IsUnknown() && config.ID.ValueString() != "" {
		branch, err = d.client.GetBranch(ctx, config.OrganizationID.ValueString(), config.ProjectID.ValueString(), config.ID.ValueString())
	} else if !config.Name.IsNull() && !config.Name.IsUnknown() && config.Name.ValueString() != "" {
		var branches []client.Branch
		branches, err = d.client.ListBranches(ctx, config.OrganizationID.ValueString(), config.ProjectID.ValueString())
		if err == nil {
			var matched *client.Branch
			matched, err = findBranchByName(branches, config.Name.ValueString())
			if err == nil {
				branch, err = d.client.GetBranch(ctx, config.OrganizationID.ValueString(), config.ProjectID.ValueString(), matched.ID)
			}
		}
	} else {
		resp.Diagnostics.AddError("Missing branch selector", "Set either id or name.")
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Unable to look up Xata branch", err.Error())
		return
	}
	resp.Diagnostics.Append(setBranchModel(ctx, &config, branch)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}

func findOrganizationByName(items []client.Organization, name string) (*client.Organization, error) {
	var match *client.Organization
	for i := range items {
		if items[i].Name == name {
			if match != nil {
				return nil, fmt.Errorf("multiple organizations are named %q; look up by ID", name)
			}
			match = &items[i]
		}
	}
	if match == nil {
		return nil, fmt.Errorf("organization named %q: %w", name, client.ErrNotFound)
	}
	return match, nil
}

func findProjectByName(items []client.Project, name string) (*client.Project, error) {
	var match *client.Project
	for i := range items {
		if items[i].Name == name {
			if match != nil {
				return nil, fmt.Errorf("multiple projects are named %q; look up by ID", name)
			}
			match = &items[i]
		}
	}
	if match == nil {
		return nil, fmt.Errorf("project named %q: %w", name, client.ErrNotFound)
	}
	return match, nil
}

func findBranchByName(items []client.Branch, name string) (*client.Branch, error) {
	var match *client.Branch
	for i := range items {
		if items[i].Name == name {
			if match != nil {
				return nil, fmt.Errorf("multiple branches are named %q; look up by ID", name)
			}
			match = &items[i]
		}
	}
	if match == nil {
		return nil, fmt.Errorf("branch named %q: %w", name, client.ErrNotFound)
	}
	return match, nil
}

func terraformStringIsKnown(value types.String) bool {
	return !value.IsNull() && !value.IsUnknown() && value.ValueString() != ""
}
