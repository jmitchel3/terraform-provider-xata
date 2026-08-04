package provider

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/mapplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/jmitchel3/terraform-provider-xata/internal/client"
)

var (
	_ resource.Resource                = &branchResource{}
	_ resource.ResourceWithConfigure   = &branchResource{}
	_ resource.ResourceWithImportState = &branchResource{}
)

type branchResource struct {
	client *client.Client
}

type branchResourceModel struct {
	ID                              types.String `tfsdk:"id"`
	OrganizationID                  types.String `tfsdk:"organization_id"`
	ProjectID                       types.String `tfsdk:"project_id"`
	Name                            types.String `tfsdk:"name"`
	Description                     types.String `tfsdk:"description"`
	ParentID                        types.String `tfsdk:"parent_id"`
	Region                          types.String `tfsdk:"region"`
	Image                           types.String `tfsdk:"image"`
	InstanceType                    types.String `tfsdk:"instance_type"`
	Replicas                        types.Int64  `tfsdk:"replicas"`
	Storage                         types.Int64  `tfsdk:"storage"`
	ScaleToZeroEnabled              types.Bool   `tfsdk:"scale_to_zero_enabled"`
	ScaleToZeroInactivityMinutes    types.Int64  `tfsdk:"scale_to_zero_inactivity_minutes"`
	PostgresConfigurationParameters types.Map    `tfsdk:"postgres_configuration_parameters"`
	PreloadLibraries                types.Set    `tfsdk:"preload_libraries"`
	PublicAccess                    types.Bool   `tfsdk:"public_access"`
	BackupsEnabled                  types.Bool   `tfsdk:"backups_enabled"`
	Status                          types.String `tfsdk:"status"`
	StatusType                      types.String `tfsdk:"status_type"`
	InstanceCount                   types.Int64  `tfsdk:"instance_count"`
	InstanceReadyCount              types.Int64  `tfsdk:"instance_ready_count"`
	CreatedAt                       types.String `tfsdk:"created_at"`
	UpdatedAt                       types.String `tfsdk:"updated_at"`
}

func NewBranchResource() resource.Resource {
	return &branchResource{}
}

func (r *branchResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_branch"
}

func (r *branchResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a Xata PostgreSQL branch. A branch can be created from a custom configuration or inherit a parent branch through copy-on-write.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Branch ID.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"organization_id": schema.StringAttribute{
				Required: true, MarkdownDescription: "ID of the organization that owns the project.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"project_id": schema.StringAttribute{
				Required: true, MarkdownDescription: "ID of the project that contains the branch.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"name": schema.StringAttribute{Required: true, MarkdownDescription: "Branch name."},
			"description": schema.StringAttribute{
				Optional: true, Computed: true, MarkdownDescription: "Branch description (up to 50 characters).",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"parent_id": schema.StringAttribute{
				Optional: true, MarkdownDescription: "Parent branch ID. When set, Xata creates a copy-on-write child branch and inherits its initial configuration.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"region": schema.StringAttribute{
				Optional: true, Computed: true, MarkdownDescription: "Deployment region. Required when `parent_id` is not set.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown(), stringplanmodifier.RequiresReplace()},
			},
			"image": schema.StringAttribute{
				Optional: true, Computed: true, MarkdownDescription: "PostgreSQL image, for example `postgres:17.7`. Required when `parent_id` is not set.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"instance_type": schema.StringAttribute{
				Optional: true, Computed: true, MarkdownDescription: "Xata instance type. Required when `parent_id` is not set.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"replicas": schema.Int64Attribute{
				Optional: true, Computed: true, MarkdownDescription: "Number of read replicas, from 0 through 4.",
				PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			},
			"storage": schema.Int64Attribute{
				Optional: true, Computed: true, MarkdownDescription: "Storage limit in GiB. Xata only permits increases.",
				PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			},
			"scale_to_zero_enabled": schema.BoolAttribute{
				Optional: true, Computed: true, MarkdownDescription: "Whether the branch hibernates after inactivity.",
				PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			},
			"scale_to_zero_inactivity_minutes": schema.Int64Attribute{
				Optional: true, Computed: true, MarkdownDescription: "Minutes of inactivity before hibernation.",
				PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			},
			"postgres_configuration_parameters": schema.MapAttribute{
				Optional: true, Computed: true, ElementType: types.StringType,
				MarkdownDescription: "PostgreSQL configuration parameters to apply to the cluster.",
				PlanModifiers:       []planmodifier.Map{mapplanmodifier.UseStateForUnknown()},
			},
			"preload_libraries": schema.SetAttribute{
				Optional: true, Computed: true, ElementType: types.StringType,
				MarkdownDescription: "PostgreSQL extensions and libraries to preload.",
				PlanModifiers:       []planmodifier.Set{setplanmodifier.UseStateForUnknown()},
			},
			"public_access":        schema.BoolAttribute{Computed: true, MarkdownDescription: "Whether the region exposes public data-plane access."},
			"backups_enabled":      schema.BoolAttribute{Computed: true, MarkdownDescription: "Whether backups are available in the branch region."},
			"status":               schema.StringAttribute{Computed: true, MarkdownDescription: "Current cluster status."},
			"status_type":          schema.StringAttribute{Computed: true, MarkdownDescription: "Structured cluster health status type."},
			"instance_count":       schema.Int64Attribute{Computed: true, MarkdownDescription: "Total database instance count."},
			"instance_ready_count": schema.Int64Attribute{Computed: true, MarkdownDescription: "Ready database instance count."},
			"created_at":           schema.StringAttribute{Computed: true, MarkdownDescription: "Creation timestamp."},
			"updated_at":           schema.StringAttribute{Computed: true, MarkdownDescription: "Last update timestamp."},
		},
	}
}

func (r *branchResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *branchResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan branchResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	input := client.BranchCreationDetails{
		Name:        plan.Name.ValueString(),
		Description: plan.Description.ValueString(),
	}
	if scaleToZeroHasConfiguredValues(plan) && !scaleToZeroIsKnown(plan) {
		resp.Diagnostics.AddError(
			"Incomplete scale-to-zero configuration",
			"Set both scale_to_zero_enabled and scale_to_zero_inactivity_minutes, or omit both to use the Xata default.",
		)
		return
	}
	if scaleToZeroIsKnown(plan) {
		scaleToZero := scaleToZeroFromModel(plan)
		input.ScaleToZero = &scaleToZero
	}
	if !plan.ParentID.IsNull() && !plan.ParentID.IsUnknown() && plan.ParentID.ValueString() != "" {
		parentID := plan.ParentID.ValueString()
		input.Mode = "inherit"
		input.ParentID = &parentID
	} else {
		if missing := missingBaseBranchFields(plan); len(missing) > 0 {
			resp.Diagnostics.AddError(
				"Incomplete base branch configuration",
				"Set "+strings.Join(missing, ", ")+" when parent_id is not set.",
			)
			return
		}
		input.Mode = "custom"
		configuration, diags := clusterConfigurationFromModel(ctx, plan)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
		input.Configuration = &configuration
	}

	created, err := r.client.CreateBranch(ctx, plan.OrganizationID.ValueString(), plan.ProjectID.ValueString(), input)
	if err != nil {
		resp.Diagnostics.AddError("Unable to create Xata branch", err.Error())
		return
	}
	plan.ID = types.StringValue(created.ID)

	branch, err := r.readAfterCreate(ctx, plan.OrganizationID.ValueString(), plan.ProjectID.ValueString(), created.ID)
	if err != nil {
		resp.Diagnostics.AddError("Unable to read newly created Xata branch", err.Error())
		return
	}
	resp.Diagnostics.Append(setBranchModel(ctx, &plan, branch)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *branchResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state branchResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	branch, err := r.client.GetBranch(ctx, state.OrganizationID.ValueString(), state.ProjectID.ValueString(), state.ID.ValueString())
	if errors.Is(err, client.ErrNotFound) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Unable to read Xata branch", err.Error())
		return
	}
	resp.Diagnostics.Append(setBranchModel(ctx, &state, branch)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *branchResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state branchResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	// Computed identifiers can be unknown in an update plan. Always address the
	// existing API object with its ID from state.
	plan.ID = state.ID

	imageChanged := !plan.Image.Equal(state.Image)
	nonImageChanged := branchNonImageChanged(plan, state)
	if imageChanged {
		image := plan.Image.ValueString()
		if err := r.client.UpdateBranch(ctx, plan.OrganizationID.ValueString(), plan.ProjectID.ValueString(), plan.ID.ValueString(), client.BranchUpdateDetails{Image: &image}); err != nil {
			resp.Diagnostics.AddError("Unable to update Xata branch image", err.Error())
			return
		}
		if nonImageChanged {
			if err := r.waitForImageUpdate(ctx, plan.OrganizationID.ValueString(), plan.ProjectID.ValueString(), plan.ID.ValueString(), image); err != nil {
				resp.Diagnostics.AddError("Xata branch image did not converge", err.Error())
				return
			}
		}
	}

	if nonImageChanged {
		input, diags := branchUpdateFromModels(ctx, plan, state)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
		if err := r.client.UpdateBranch(ctx, plan.OrganizationID.ValueString(), plan.ProjectID.ValueString(), plan.ID.ValueString(), input); err != nil {
			resp.Diagnostics.AddError("Unable to update Xata branch", err.Error())
			return
		}
	}

	branch, err := r.readAfterUpdate(ctx, plan)
	if err != nil {
		resp.Diagnostics.AddError("Unable to read updated Xata branch", err.Error())
		return
	}
	resp.Diagnostics.Append(setBranchModel(ctx, &plan, branch)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *branchResource) waitForImageUpdate(ctx context.Context, organizationID, projectID, branchID, image string) error {
	deadline := time.NewTimer(10 * time.Minute)
	defer deadline.Stop()
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for {
		branch, err := r.client.GetBranch(ctx, organizationID, projectID, branchID)
		if err != nil {
			return err
		}
		if branch.Configuration.Image == image {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-deadline.C:
			return fmt.Errorf("timed out waiting for branch %s to use image %s", branchID, image)
		case <-ticker.C:
		}
	}
}

func (r *branchResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state branchResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	err := r.client.DeleteBranch(ctx, state.OrganizationID.ValueString(), state.ProjectID.ValueString(), state.ID.ValueString())
	if err != nil && !errors.Is(err, client.ErrNotFound) {
		resp.Diagnostics.AddError("Unable to delete Xata branch", err.Error())
	}
}

func (r *branchResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.Split(req.ID, "/")
	if len(parts) != 3 || parts[0] == "" || parts[1] == "" || parts[2] == "" {
		resp.Diagnostics.AddError("Invalid branch import ID", "Use <organization_id>/<project_id>/<branch_id>.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("organization_id"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("project_id"), parts[1])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[2])...)
}

func (r *branchResource) readAfterCreate(ctx context.Context, organizationID, projectID, branchID string) (*client.Branch, error) {
	deadline := time.NewTimer(20 * time.Minute)
	defer deadline.Stop()
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for {
		branch, err := r.client.GetBranch(ctx, organizationID, projectID, branchID)
		if err == nil {
			if branch.Status.StatusType == "STATUS_TYPE_HEALTHY" ||
				(branch.Status.InstanceCount > 0 && branch.Status.InstanceReadyCount == branch.Status.InstanceCount) {
				return branch, nil
			}
			if branch.Status.StatusType == "STATUS_TYPE_FAULT" {
				return nil, fmt.Errorf("branch %s entered a fault state: %s", branchID, branch.Status.Status)
			}
		}
		if err != nil && !errors.Is(err, client.ErrNotFound) {
			return nil, err
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-deadline.C:
			return nil, fmt.Errorf("timed out waiting for branch %s to become healthy", branchID)
		case <-ticker.C:
		}
	}
}

func (r *branchResource) readAfterUpdate(ctx context.Context, plan branchResourceModel) (*client.Branch, error) {
	deadline := time.NewTimer(10 * time.Minute)
	defer deadline.Stop()
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for {
		branch, err := r.client.GetBranch(ctx, plan.OrganizationID.ValueString(), plan.ProjectID.ValueString(), plan.ID.ValueString())
		if err != nil {
			return nil, err
		}
		if branchMatchesPlan(ctx, branch, plan) {
			return branch, nil
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-deadline.C:
			return nil, fmt.Errorf("timed out waiting for branch %s configuration to converge", plan.ID.ValueString())
		case <-ticker.C:
		}
	}
}

func missingBaseBranchFields(model branchResourceModel) []string {
	var missing []string
	if model.Region.IsNull() || model.Region.IsUnknown() || model.Region.ValueString() == "" {
		missing = append(missing, "region")
	}
	if model.Image.IsNull() || model.Image.IsUnknown() || model.Image.ValueString() == "" {
		missing = append(missing, "image")
	}
	if model.InstanceType.IsNull() || model.InstanceType.IsUnknown() || model.InstanceType.ValueString() == "" {
		missing = append(missing, "instance_type")
	}
	return missing
}

func scaleToZeroIsKnown(model branchResourceModel) bool {
	return !model.ScaleToZeroEnabled.IsNull() && !model.ScaleToZeroEnabled.IsUnknown() &&
		!model.ScaleToZeroInactivityMinutes.IsNull() && !model.ScaleToZeroInactivityMinutes.IsUnknown()
}

func scaleToZeroHasConfiguredValues(model branchResourceModel) bool {
	return terraformBoolIsKnown(model.ScaleToZeroEnabled) || terraformInt64IsKnown(model.ScaleToZeroInactivityMinutes)
}

func scaleToZeroFromModel(model branchResourceModel) client.ScaleToZeroConfiguration {
	return client.ScaleToZeroConfiguration{
		Enabled: model.ScaleToZeroEnabled.ValueBool(), InactivityPeriodMinutes: model.ScaleToZeroInactivityMinutes.ValueInt64(),
	}
}

func clusterConfigurationFromModel(ctx context.Context, model branchResourceModel) (client.ClusterConfiguration, diag.Diagnostics) {
	var diags diag.Diagnostics
	replicas := int64(0)
	if !model.Replicas.IsNull() && !model.Replicas.IsUnknown() {
		replicas = model.Replicas.ValueInt64()
	}
	configuration := client.ClusterConfiguration{
		Region:       model.Region.ValueString(),
		Image:        model.Image.ValueString(),
		InstanceType: model.InstanceType.ValueString(),
		Replicas:     replicas,
	}
	if !model.Storage.IsNull() && !model.Storage.IsUnknown() {
		storage := model.Storage.ValueInt64()
		configuration.Storage = &storage
	}
	if !model.PostgresConfigurationParameters.IsNull() && !model.PostgresConfigurationParameters.IsUnknown() {
		diags.Append(model.PostgresConfigurationParameters.ElementsAs(ctx, &configuration.PostgresConfigurationParameters, false)...)
	}
	if !model.PreloadLibraries.IsNull() && !model.PreloadLibraries.IsUnknown() {
		diags.Append(model.PreloadLibraries.ElementsAs(ctx, &configuration.PreloadLibraries, false)...)
	}
	return configuration, diags
}

func branchUpdateFromModels(ctx context.Context, plan, state branchResourceModel) (client.BranchUpdateDetails, diag.Diagnostics) {
	var diags diag.Diagnostics
	input := client.BranchUpdateDetails{}
	if !plan.Name.Equal(state.Name) {
		name := plan.Name.ValueString()
		input.Name = &name
	}
	if !plan.Description.Equal(state.Description) {
		description := plan.Description.ValueString()
		input.Description = &description
	}
	if !plan.Replicas.Equal(state.Replicas) {
		replicas := plan.Replicas.ValueInt64()
		input.Replicas = &replicas
	}
	if !plan.InstanceType.Equal(state.InstanceType) {
		instanceType := plan.InstanceType.ValueString()
		input.InstanceType = &instanceType
	}
	if !plan.Storage.Equal(state.Storage) && !plan.Storage.IsNull() && !plan.Storage.IsUnknown() {
		storage := plan.Storage.ValueInt64()
		input.Storage = &storage
	}
	if !plan.ScaleToZeroEnabled.Equal(state.ScaleToZeroEnabled) ||
		!plan.ScaleToZeroInactivityMinutes.Equal(state.ScaleToZeroInactivityMinutes) {
		scaleToZero := scaleToZeroFromModel(plan)
		input.ScaleToZero = &scaleToZero
	}
	if !plan.PostgresConfigurationParameters.Equal(state.PostgresConfigurationParameters) &&
		!plan.PostgresConfigurationParameters.IsNull() && !plan.PostgresConfigurationParameters.IsUnknown() {
		values := make(map[string]string)
		diags.Append(plan.PostgresConfigurationParameters.ElementsAs(ctx, &values, false)...)
		input.PostgresConfigurationParameters = &values
	}
	if !plan.PreloadLibraries.Equal(state.PreloadLibraries) &&
		!plan.PreloadLibraries.IsNull() && !plan.PreloadLibraries.IsUnknown() {
		values := make([]string, 0)
		diags.Append(plan.PreloadLibraries.ElementsAs(ctx, &values, false)...)
		input.PreloadLibraries = &values
	}
	return input, diags
}

func branchNonImageChanged(plan, state branchResourceModel) bool {
	return !plan.Name.Equal(state.Name) || !plan.Description.Equal(state.Description) ||
		!plan.Replicas.Equal(state.Replicas) || !plan.Storage.Equal(state.Storage) ||
		!plan.InstanceType.Equal(state.InstanceType) || !plan.ScaleToZeroEnabled.Equal(state.ScaleToZeroEnabled) ||
		!plan.ScaleToZeroInactivityMinutes.Equal(state.ScaleToZeroInactivityMinutes) ||
		!plan.PostgresConfigurationParameters.Equal(state.PostgresConfigurationParameters) ||
		!plan.PreloadLibraries.Equal(state.PreloadLibraries)
}

func branchMatchesPlan(ctx context.Context, branch *client.Branch, plan branchResourceModel) bool {
	if branch.Name != plan.Name.ValueString() || branch.Description != plan.Description.ValueString() ||
		branch.Configuration.Image != plan.Image.ValueString() || branch.Configuration.InstanceType != plan.InstanceType.ValueString() ||
		branch.Configuration.Replicas != plan.Replicas.ValueInt64() ||
		branch.ScaleToZero.Enabled != plan.ScaleToZeroEnabled.ValueBool() ||
		branch.ScaleToZero.InactivityPeriodMinutes != plan.ScaleToZeroInactivityMinutes.ValueInt64() {
		return false
	}
	if !plan.Storage.IsNull() && !plan.Storage.IsUnknown() {
		if branch.Configuration.Storage == nil || *branch.Configuration.Storage != plan.Storage.ValueInt64() {
			return false
		}
	}
	if !plan.PostgresConfigurationParameters.IsNull() && !plan.PostgresConfigurationParameters.IsUnknown() {
		var expected map[string]string
		if plan.PostgresConfigurationParameters.ElementsAs(ctx, &expected, false).HasError() || !stringMapEqual(expected, branch.Configuration.PostgresConfigurationParameters) {
			return false
		}
	}
	if !plan.PreloadLibraries.IsNull() && !plan.PreloadLibraries.IsUnknown() {
		var expected []string
		if plan.PreloadLibraries.ElementsAs(ctx, &expected, false).HasError() || !stringSetEqual(expected, branch.Configuration.PreloadLibraries) {
			return false
		}
	}
	return true
}

func stringMapEqual(left, right map[string]string) bool {
	if len(left) != len(right) {
		return false
	}
	for key, value := range left {
		if right[key] != value {
			return false
		}
	}
	return true
}

func stringSetEqual(left, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	values := make(map[string]int, len(left))
	for _, value := range left {
		values[value]++
	}
	for _, value := range right {
		values[value]--
		if values[value] < 0 {
			return false
		}
	}
	return true
}

func setBranchModel(ctx context.Context, model *branchResourceModel, branch *client.Branch) diag.Diagnostics {
	var diags diag.Diagnostics
	model.ID = types.StringValue(branch.ID)
	model.Name = types.StringValue(branch.Name)
	model.Description = types.StringValue(branch.Description)
	if branch.ParentID == nil {
		model.ParentID = types.StringNull()
	} else {
		model.ParentID = types.StringValue(*branch.ParentID)
	}
	model.Region = types.StringValue(branch.Region)
	model.Image = types.StringValue(branch.Configuration.Image)
	model.InstanceType = types.StringValue(branch.Configuration.InstanceType)
	model.Replicas = types.Int64Value(branch.Configuration.Replicas)
	if branch.Configuration.Storage == nil {
		model.Storage = types.Int64Null()
	} else {
		model.Storage = types.Int64Value(*branch.Configuration.Storage)
	}
	model.ScaleToZeroEnabled = types.BoolValue(branch.ScaleToZero.Enabled)
	model.ScaleToZeroInactivityMinutes = types.Int64Value(branch.ScaleToZero.InactivityPeriodMinutes)
	model.PostgresConfigurationParameters, diags = types.MapValueFrom(ctx, types.StringType, branch.Configuration.PostgresConfigurationParameters)
	var setDiags diag.Diagnostics
	model.PreloadLibraries, setDiags = types.SetValueFrom(ctx, types.StringType, branch.Configuration.PreloadLibraries)
	diags.Append(setDiags...)
	model.PublicAccess = types.BoolValue(branch.PublicAccess)
	model.BackupsEnabled = types.BoolValue(branch.BackupsEnabled)
	model.Status = types.StringValue(branch.Status.Status)
	model.StatusType = types.StringValue(branch.Status.StatusType)
	model.InstanceCount = types.Int64Value(branch.Status.InstanceCount)
	model.InstanceReadyCount = types.Int64Value(branch.Status.InstanceReadyCount)
	model.CreatedAt = types.StringValue(branch.CreatedAt)
	model.UpdatedAt = types.StringValue(branch.UpdatedAt)
	return diags
}
