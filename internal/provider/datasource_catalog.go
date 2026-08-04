package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/jmitchel3/terraform-provider-xata/internal/client"
)

var (
	_ datasource.DataSource              = &regionsDataSource{}
	_ datasource.DataSourceWithConfigure = &regionsDataSource{}
	_ datasource.DataSource              = &instanceTypesDataSource{}
	_ datasource.DataSourceWithConfigure = &instanceTypesDataSource{}
	_ datasource.DataSource              = &imagesDataSource{}
	_ datasource.DataSourceWithConfigure = &imagesDataSource{}
)

type regionsDataSource struct{ client *client.Client }
type instanceTypesDataSource struct{ client *client.Client }
type imagesDataSource struct{ client *client.Client }

type regionsDataSourceModel struct {
	OrganizationID types.String `tfsdk:"organization_id"`
	Regions        types.List   `tfsdk:"regions"`
}

type regionModel struct {
	ID             types.String `tfsdk:"id"`
	Provider       types.String `tfsdk:"provider"`
	PublicAccess   types.Bool   `tfsdk:"public_access"`
	BackupsEnabled types.Bool   `tfsdk:"backups_enabled"`
	OrganizationID types.String `tfsdk:"organization_id"`
}

func NewRegionsDataSource() datasource.DataSource { return &regionsDataSource{} }

func (d *regionsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_regions"
}

func (d *regionsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "Lists deployment regions available to an organization.", Attributes: map[string]schema.Attribute{
		"organization_id": schema.StringAttribute{Required: true, MarkdownDescription: "Organization ID."},
		"regions": schema.ListNestedAttribute{Computed: true, NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
			"id":              schema.StringAttribute{Computed: true},
			"provider":        schema.StringAttribute{Computed: true},
			"public_access":   schema.BoolAttribute{Computed: true},
			"backups_enabled": schema.BoolAttribute{Computed: true},
			"organization_id": schema.StringAttribute{Computed: true},
		}}},
	}}
}

func (d *regionsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = dataSourceClient(req.ProviderData, &resp.Diagnostics)
}

func (d *regionsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config regionsDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	regions, err := d.client.ListRegions(ctx, config.OrganizationID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Unable to list Xata regions", err.Error())
		return
	}
	items := make([]regionModel, 0, len(regions))
	for _, region := range regions {
		organizationID := types.StringNull()
		if region.OrganizationID != nil {
			organizationID = types.StringValue(*region.OrganizationID)
		}
		items = append(items, regionModel{
			ID: types.StringValue(region.ID), Provider: types.StringValue(region.Provider),
			PublicAccess: types.BoolValue(region.PublicAccess), BackupsEnabled: types.BoolValue(region.BackupsEnabled),
			OrganizationID: organizationID,
		})
	}
	var diags diag.Diagnostics
	config.Regions, diags = types.ListValueFrom(ctx, regionAttributeType(), items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}

type instanceTypesDataSourceModel struct {
	OrganizationID types.String `tfsdk:"organization_id"`
	Region         types.String `tfsdk:"region"`
	InstanceTypes  types.List   `tfsdk:"instance_types"`
}

type instanceTypeModel struct {
	Name               types.String  `tfsdk:"name"`
	VCPUs              types.Int64   `tfsdk:"vcpus"`
	RAM                types.Int64   `tfsdk:"ram"`
	HourlyRate         types.Float64 `tfsdk:"hourly_rate"`
	StorageMonthlyRate types.Float64 `tfsdk:"storage_monthly_rate"`
	Region             types.String  `tfsdk:"region"`
}

func NewInstanceTypesDataSource() datasource.DataSource { return &instanceTypesDataSource{} }

func (d *instanceTypesDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_instance_types"
}

func (d *instanceTypesDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "Lists instance types and current pricing available in a region.", Attributes: map[string]schema.Attribute{
		"organization_id": schema.StringAttribute{Required: true},
		"region":          schema.StringAttribute{Required: true},
		"instance_types": schema.ListNestedAttribute{Computed: true, NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
			"name":                 schema.StringAttribute{Computed: true},
			"vcpus":                schema.Int64Attribute{Computed: true},
			"ram":                  schema.Int64Attribute{Computed: true, MarkdownDescription: "Memory in GiB."},
			"hourly_rate":          schema.Float64Attribute{Computed: true},
			"storage_monthly_rate": schema.Float64Attribute{Computed: true},
			"region":               schema.StringAttribute{Computed: true},
		}}},
	}}
}

func (d *instanceTypesDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = dataSourceClient(req.ProviderData, &resp.Diagnostics)
}

func (d *instanceTypesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config instanceTypesDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	instanceTypes, err := d.client.ListInstanceTypes(ctx, config.OrganizationID.ValueString(), config.Region.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Unable to list Xata instance types", err.Error())
		return
	}
	items := make([]instanceTypeModel, 0, len(instanceTypes))
	for _, instanceType := range instanceTypes {
		items = append(items, instanceTypeModel{
			Name: types.StringValue(instanceType.Name), VCPUs: types.Int64Value(instanceType.VCPUs), RAM: types.Int64Value(instanceType.RAM),
			HourlyRate: types.Float64Value(instanceType.HourlyRate), StorageMonthlyRate: types.Float64Value(instanceType.StorageMonthlyRate),
			Region: types.StringValue(instanceType.Region),
		})
	}
	var diags diag.Diagnostics
	config.InstanceTypes, diags = types.ListValueFrom(ctx, instanceTypeAttributeType(), items)
	resp.Diagnostics.Append(diags...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}

type imagesDataSourceModel struct {
	OrganizationID types.String `tfsdk:"organization_id"`
	Region         types.String `tfsdk:"region"`
	Images         types.List   `tfsdk:"images"`
}

type imageModel struct {
	Name         types.String `tfsdk:"name"`
	MajorVersion types.String `tfsdk:"major_version"`
	FullVersion  types.String `tfsdk:"full_version"`
	Regions      types.Set    `tfsdk:"regions"`
}

func NewImagesDataSource() datasource.DataSource { return &imagesDataSource{} }

func (d *imagesDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_images"
}

func (d *imagesDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "Lists PostgreSQL images available to an organization.", Attributes: map[string]schema.Attribute{
		"organization_id": schema.StringAttribute{Required: true},
		"region":          schema.StringAttribute{Optional: true},
		"images": schema.ListNestedAttribute{Computed: true, NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
			"name":          schema.StringAttribute{Computed: true},
			"major_version": schema.StringAttribute{Computed: true},
			"full_version":  schema.StringAttribute{Computed: true},
			"regions":       schema.SetAttribute{Computed: true, ElementType: types.StringType},
		}}},
	}}
}

func (d *imagesDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = dataSourceClient(req.ProviderData, &resp.Diagnostics)
}

func (d *imagesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config imagesDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	images, err := d.client.ListImages(ctx, config.OrganizationID.ValueString(), config.Region.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Unable to list Xata images", err.Error())
		return
	}
	items := make([]imageModel, 0, len(images))
	for _, apiImage := range images {
		regions, diags := types.SetValueFrom(ctx, types.StringType, apiImage.Regions)
		resp.Diagnostics.Append(diags...)
		items = append(items, imageModel{
			Name: types.StringValue(apiImage.Name), MajorVersion: types.StringValue(apiImage.MajorVersion),
			FullVersion: types.StringValue(apiImage.FullVersion), Regions: regions,
		})
	}
	var diags diag.Diagnostics
	config.Images, diags = types.ListValueFrom(ctx, imageAttributeType(), items)
	resp.Diagnostics.Append(diags...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}

func dataSourceClient(providerData any, diagnostics *diag.Diagnostics) *client.Client {
	if providerData == nil {
		return nil
	}
	apiClient, ok := providerData.(*client.Client)
	if !ok {
		diagnostics.AddError("Unexpected provider data type", fmt.Sprintf("Expected *client.Client, got %T", providerData))
		return nil
	}
	return apiClient
}

func regionAttributeType() attr.Type {
	return types.ObjectType{AttrTypes: map[string]attr.Type{
		"id": types.StringType, "provider": types.StringType, "public_access": types.BoolType,
		"backups_enabled": types.BoolType, "organization_id": types.StringType,
	}}
}

func instanceTypeAttributeType() attr.Type {
	return types.ObjectType{AttrTypes: map[string]attr.Type{
		"name": types.StringType, "vcpus": types.Int64Type, "ram": types.Int64Type,
		"hourly_rate": types.Float64Type, "storage_monthly_rate": types.Float64Type, "region": types.StringType,
	}}
}

func imageAttributeType() attr.Type {
	return types.ObjectType{AttrTypes: map[string]attr.Type{
		"name": types.StringType, "major_version": types.StringType, "full_version": types.StringType,
		"regions": types.SetType{ElemType: types.StringType},
	}}
}
