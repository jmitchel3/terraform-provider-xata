package provider

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/jmitchel3/terraform-provider-xata/internal/client"
)

var (
	_ resource.Resource                = &projectResource{}
	_ resource.ResourceWithConfigure   = &projectResource{}
	_ resource.ResourceWithImportState = &projectResource{}
)

type projectResource struct {
	client *client.Client
}

type projectResourceModel struct {
	ID                                 types.String `tfsdk:"id"`
	OrganizationID                     types.String `tfsdk:"organization_id"`
	Name                               types.String `tfsdk:"name"`
	BaseBranchScaleToZeroEnabled       types.Bool   `tfsdk:"base_branch_scale_to_zero_enabled"`
	BaseBranchInactivityPeriodMinutes  types.Int64  `tfsdk:"base_branch_inactivity_period_minutes"`
	ChildBranchScaleToZeroEnabled      types.Bool   `tfsdk:"child_branch_scale_to_zero_enabled"`
	ChildBranchInactivityPeriodMinutes types.Int64  `tfsdk:"child_branch_inactivity_period_minutes"`
	CreatedAt                          types.String `tfsdk:"created_at"`
	UpdatedAt                          types.String `tfsdk:"updated_at"`
}

func NewProjectResource() resource.Resource {
	return &projectResource{}
}

func (r *projectResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_project"
}

func (r *projectResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a Xata project, the container for PostgreSQL branches.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Project ID.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"organization_id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "ID of the organization that owns the project.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"name": schema.StringAttribute{Required: true, MarkdownDescription: "Project name."},
			"base_branch_scale_to_zero_enabled": schema.BoolAttribute{
				Optional: true, Computed: true,
				MarkdownDescription: "Whether base branches hibernate after inactivity.",
				PlanModifiers:       []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			},
			"base_branch_inactivity_period_minutes": schema.Int64Attribute{
				Optional: true, Computed: true,
				MarkdownDescription: "Minutes of inactivity before a base branch hibernates.",
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			},
			"child_branch_scale_to_zero_enabled": schema.BoolAttribute{
				Optional: true, Computed: true,
				MarkdownDescription: "Whether child branches hibernate after inactivity.",
				PlanModifiers:       []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			},
			"child_branch_inactivity_period_minutes": schema.Int64Attribute{
				Optional: true, Computed: true,
				MarkdownDescription: "Minutes of inactivity before a child branch hibernates.",
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			},
			"created_at": schema.StringAttribute{Computed: true, MarkdownDescription: "Creation timestamp."},
			"updated_at": schema.StringAttribute{Computed: true, MarkdownDescription: "Last update timestamp."},
		},
	}
}

func (r *projectResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	apiClient, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected provider data type", fmt.Sprintf("Expected *client.Client, got %T", req.ProviderData))
		return
	}
	r.client = apiClient
}

func (r *projectResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan projectResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	name := plan.Name.ValueString()
	input := client.ProjectWrite{Name: &name}
	project, err := r.client.CreateProject(ctx, plan.OrganizationID.ValueString(), input)
	if err != nil {
		resp.Diagnostics.AddError("Unable to create Xata project", err.Error())
		return
	}
	if projectConfigurationHasConfiguredValues(plan) {
		configuration := mergeProjectConfiguration(plan, project.Configuration)
		updatedProject, updateErr := r.client.UpdateProject(ctx, plan.OrganizationID.ValueString(), project.ID, client.ProjectWrite{Configuration: &configuration})
		if updateErr != nil {
			setProjectModel(&plan, project)
			resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
			resp.Diagnostics.AddError("Unable to configure Xata project", updateErr.Error())
			return
		}
		project = updatedProject
	}
	setProjectModel(&plan, project)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *projectResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state projectResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	project, err := r.client.GetProject(ctx, state.OrganizationID.ValueString(), state.ID.ValueString())
	if errors.Is(err, client.ErrNotFound) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Unable to read Xata project", err.Error())
		return
	}
	setProjectModel(&state, project)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *projectResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state projectResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	plan.ID = state.ID

	name := plan.Name.ValueString()
	config := projectConfigurationFromModel(plan)
	project, err := r.client.UpdateProject(ctx, plan.OrganizationID.ValueString(), plan.ID.ValueString(), client.ProjectWrite{
		Name:          &name,
		Configuration: &config,
	})
	if err != nil {
		resp.Diagnostics.AddError("Unable to update Xata project", err.Error())
		return
	}
	setProjectModel(&plan, project)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *projectResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state projectResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	err := r.client.DeleteProject(ctx, state.OrganizationID.ValueString(), state.ID.ValueString())
	if err != nil && !errors.Is(err, client.ErrNotFound) {
		resp.Diagnostics.AddError("Unable to delete Xata project", err.Error())
	}
}

func (r *projectResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.Split(req.ID, "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		resp.Diagnostics.AddError("Invalid project import ID", "Use <organization_id>/<project_id>.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("organization_id"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[1])...)
}

func projectConfigurationHasConfiguredValues(model projectResourceModel) bool {
	return terraformBoolIsKnown(model.BaseBranchScaleToZeroEnabled) ||
		terraformInt64IsKnown(model.BaseBranchInactivityPeriodMinutes) ||
		terraformBoolIsKnown(model.ChildBranchScaleToZeroEnabled) ||
		terraformInt64IsKnown(model.ChildBranchInactivityPeriodMinutes)
}

func mergeProjectConfiguration(model projectResourceModel, configuration client.ProjectConfiguration) client.ProjectConfiguration {
	if terraformBoolIsKnown(model.BaseBranchScaleToZeroEnabled) {
		configuration.ScaleToZero.BaseBranches.Enabled = model.BaseBranchScaleToZeroEnabled.ValueBool()
	}
	if terraformInt64IsKnown(model.BaseBranchInactivityPeriodMinutes) {
		configuration.ScaleToZero.BaseBranches.InactivityPeriodMinutes = model.BaseBranchInactivityPeriodMinutes.ValueInt64()
	}
	if terraformBoolIsKnown(model.ChildBranchScaleToZeroEnabled) {
		configuration.ScaleToZero.ChildBranches.Enabled = model.ChildBranchScaleToZeroEnabled.ValueBool()
	}
	if terraformInt64IsKnown(model.ChildBranchInactivityPeriodMinutes) {
		configuration.ScaleToZero.ChildBranches.InactivityPeriodMinutes = model.ChildBranchInactivityPeriodMinutes.ValueInt64()
	}
	return configuration
}

func terraformBoolIsKnown(value types.Bool) bool {
	return !value.IsNull() && !value.IsUnknown()
}

func terraformInt64IsKnown(value types.Int64) bool {
	return !value.IsNull() && !value.IsUnknown()
}

func projectConfigurationFromModel(model projectResourceModel) client.ProjectConfiguration {
	return client.ProjectConfiguration{ScaleToZero: client.ProjectScaleToZeroConfiguration{
		BaseBranches: client.ScaleToZeroConfiguration{
			Enabled: model.BaseBranchScaleToZeroEnabled.ValueBool(), InactivityPeriodMinutes: model.BaseBranchInactivityPeriodMinutes.ValueInt64(),
		},
		ChildBranches: client.ScaleToZeroConfiguration{
			Enabled: model.ChildBranchScaleToZeroEnabled.ValueBool(), InactivityPeriodMinutes: model.ChildBranchInactivityPeriodMinutes.ValueInt64(),
		},
	}}
}

func setProjectModel(model *projectResourceModel, project *client.Project) {
	model.ID = types.StringValue(project.ID)
	model.Name = types.StringValue(project.Name)
	model.BaseBranchScaleToZeroEnabled = types.BoolValue(project.Configuration.ScaleToZero.BaseBranches.Enabled)
	model.BaseBranchInactivityPeriodMinutes = types.Int64Value(project.Configuration.ScaleToZero.BaseBranches.InactivityPeriodMinutes)
	model.ChildBranchScaleToZeroEnabled = types.BoolValue(project.Configuration.ScaleToZero.ChildBranches.Enabled)
	model.ChildBranchInactivityPeriodMinutes = types.Int64Value(project.Configuration.ScaleToZero.ChildBranches.InactivityPeriodMinutes)
	model.CreatedAt = types.StringValue(project.CreatedAt)
	model.UpdatedAt = types.StringValue(project.UpdatedAt)
}
