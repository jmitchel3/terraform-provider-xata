package provider

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/jmitchel3/terraform-provider-xata/internal/client"
)

var (
	_ resource.Resource                = &organizationAPIKeyResource{}
	_ resource.ResourceWithConfigure   = &organizationAPIKeyResource{}
	_ resource.ResourceWithImportState = &organizationAPIKeyResource{}
)

type organizationAPIKeyResource struct {
	client *client.Client
}

type organizationAPIKeyResourceModel struct {
	ID             types.String `tfsdk:"id"`
	OrganizationID types.String `tfsdk:"organization_id"`
	Name           types.String `tfsdk:"name"`
	Expiry         types.String `tfsdk:"expiry"`
	Scopes         types.Set    `tfsdk:"scopes"`
	Projects       types.Set    `tfsdk:"projects"`
	Branches       types.Set    `tfsdk:"branches"`
	Preview        types.String `tfsdk:"preview"`
	Token          types.String `tfsdk:"token"`
	CreatedAt      types.String `tfsdk:"created_at"`
	LastUsed       types.String `tfsdk:"last_used"`
	CreatedBy      types.String `tfsdk:"created_by"`
	CreatedByKey   types.String `tfsdk:"created_by_key"`
}

func NewOrganizationAPIKeyResource() resource.Resource {
	return &organizationAPIKeyResource{}
}

func (r *organizationAPIKeyResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_organization_api_key"
}

func (r *organizationAPIKeyResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	replaceString := []planmodifier.String{stringplanmodifier.RequiresReplace()}
	replaceSet := []planmodifier.Set{setplanmodifier.RequiresReplace()}
	resp.Schema = schema.Schema{
		MarkdownDescription: "Creates an API key scoped to a Xata organization. The token is returned only at creation and stored as a sensitive Terraform state value.",
		Attributes: map[string]schema.Attribute{
			"id":              schema.StringAttribute{Computed: true, MarkdownDescription: "API key ID."},
			"organization_id": schema.StringAttribute{Required: true, PlanModifiers: replaceString, MarkdownDescription: "Organization ID."},
			"name":            schema.StringAttribute{Required: true, PlanModifiers: replaceString, MarkdownDescription: "API key name."},
			"expiry":          schema.StringAttribute{Optional: true, PlanModifiers: replaceString, MarkdownDescription: "Optional RFC 3339 expiration timestamp."},
			"scopes": schema.SetAttribute{
				Optional: true, Computed: true, ElementType: types.StringType, PlanModifiers: replaceSet,
				MarkdownDescription: "Optional API key scopes.",
			},
			"projects": schema.SetAttribute{
				Optional: true, Computed: true, ElementType: types.StringType, PlanModifiers: replaceSet,
				MarkdownDescription: "Project IDs to which the key is limited.",
			},
			"branches": schema.SetAttribute{
				Optional: true, Computed: true, ElementType: types.StringType, PlanModifiers: replaceSet,
				MarkdownDescription: "Branch IDs to which the key is limited.",
			},
			"preview":        schema.StringAttribute{Computed: true, MarkdownDescription: "Non-secret key preview."},
			"token":          schema.StringAttribute{Computed: true, Sensitive: true, MarkdownDescription: "API key token. Xata returns this value only once."},
			"created_at":     schema.StringAttribute{Computed: true, MarkdownDescription: "Creation timestamp."},
			"last_used":      schema.StringAttribute{Computed: true, MarkdownDescription: "Last-used timestamp, if any."},
			"created_by":     schema.StringAttribute{Computed: true, MarkdownDescription: "ID of the user that created the key, if applicable."},
			"created_by_key": schema.StringAttribute{Computed: true, MarkdownDescription: "ID of the API key that created this key, if applicable."},
		},
	}
}

func (r *organizationAPIKeyResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *organizationAPIKeyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan organizationAPIKeyResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	input := client.CreateAPIKeyRequest{Name: plan.Name.ValueString()}
	if !plan.Expiry.IsNull() && !plan.Expiry.IsUnknown() && plan.Expiry.ValueString() != "" {
		expiry := plan.Expiry.ValueString()
		input.Expiry = &expiry
	}
	resp.Diagnostics.Append(stringSetElements(ctx, plan.Scopes, &input.Scopes)...)
	resp.Diagnostics.Append(stringSetElements(ctx, plan.Projects, &input.Projects)...)
	resp.Diagnostics.Append(stringSetElements(ctx, plan.Branches, &input.Branches)...)
	if resp.Diagnostics.HasError() {
		return
	}

	key, err := r.client.CreateOrganizationAPIKey(ctx, plan.OrganizationID.ValueString(), input)
	if err != nil {
		resp.Diagnostics.AddError("Unable to create Xata organization API key", err.Error())
		return
	}
	resp.Diagnostics.Append(setAPIKeyModel(ctx, &plan, key, true)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *organizationAPIKeyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state organizationAPIKeyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	keys, err := r.client.ListOrganizationAPIKeys(ctx, state.OrganizationID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Unable to read Xata organization API key", err.Error())
		return
	}
	for i := range keys {
		if keys[i].ID == state.ID.ValueString() {
			resp.Diagnostics.Append(setAPIKeyModel(ctx, &state, &keys[i], false)...)
			resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
			return
		}
	}
	resp.State.RemoveResource(ctx)
}

func (r *organizationAPIKeyResource) Update(_ context.Context, _ resource.UpdateRequest, resp *resource.UpdateResponse) {
	resp.Diagnostics.AddError("API key update is unsupported", "All configurable API key attributes require replacement.")
}

func (r *organizationAPIKeyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state organizationAPIKeyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	err := r.client.DeleteOrganizationAPIKey(ctx, state.OrganizationID.ValueString(), state.ID.ValueString())
	if err != nil && !errors.Is(err, client.ErrNotFound) {
		resp.Diagnostics.AddError("Unable to delete Xata organization API key", err.Error())
	}
}

func (r *organizationAPIKeyResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.Split(req.ID, "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		resp.Diagnostics.AddError("Invalid API key import ID", "Use <organization_id>/<api_key_id>.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("organization_id"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[1])...)
}

func stringSetElements(ctx context.Context, set types.Set, target *[]string) diag.Diagnostics {
	if set.IsNull() || set.IsUnknown() {
		return nil
	}
	return set.ElementsAs(ctx, target, false)
}

func setAPIKeyModel(ctx context.Context, model *organizationAPIKeyResourceModel, key *client.APIKey, includeToken bool) diag.Diagnostics {
	var diags diag.Diagnostics
	model.ID = types.StringValue(key.ID)
	model.Name = types.StringValue(key.Name)
	model.Preview = types.StringValue(key.Preview)
	model.CreatedAt = types.StringValue(key.CreatedAt)
	if key.Expiry == nil {
		model.Expiry = types.StringNull()
	} else {
		model.Expiry = types.StringValue(*key.Expiry)
	}
	if key.LastUsed == nil {
		model.LastUsed = types.StringNull()
	} else {
		model.LastUsed = types.StringValue(*key.LastUsed)
	}
	if key.CreatedBy == nil {
		model.CreatedBy = types.StringNull()
	} else {
		model.CreatedBy = types.StringValue(*key.CreatedBy)
	}
	if key.CreatedByKey == nil {
		model.CreatedByKey = types.StringNull()
	} else {
		model.CreatedByKey = types.StringValue(*key.CreatedByKey)
	}
	if includeToken {
		model.Token = types.StringValue(key.Token)
	}
	var valueDiags diag.Diagnostics
	model.Scopes, valueDiags = types.SetValueFrom(ctx, types.StringType, key.Scopes)
	diags.Append(valueDiags...)
	model.Projects, valueDiags = types.SetValueFrom(ctx, types.StringType, key.Projects)
	diags.Append(valueDiags...)
	model.Branches, valueDiags = types.SetValueFrom(ctx, types.StringType, key.Branches)
	diags.Append(valueDiags...)
	return diags
}
