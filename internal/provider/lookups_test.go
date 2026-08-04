package provider

import (
	"context"
	"errors"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/jmitchel3/terraform-provider-xata/internal/client"
)

func TestFindProjectByName(t *testing.T) {
	t.Parallel()
	items := []client.Project{{ID: "one", Name: "app"}, {ID: "two", Name: "other"}}
	project, err := findProjectByName(items, "app")
	if err != nil {
		t.Fatal(err)
	}
	if project.ID != "one" {
		t.Fatalf("ID = %q, want one", project.ID)
	}
	_, err = findProjectByName(items, "missing")
	if !errors.Is(err, client.ErrNotFound) {
		t.Fatalf("error = %v, want ErrNotFound", err)
	}
}

func TestFindBranchByNameRejectsDuplicates(t *testing.T) {
	t.Parallel()
	items := []client.Branch{{ID: "one", Name: "dev"}, {ID: "two", Name: "dev"}}
	if _, err := findBranchByName(items, "dev"); err == nil {
		t.Fatal("expected duplicate-name error")
	}
}

func TestMergeProjectConfiguration(t *testing.T) {
	t.Parallel()
	current := client.ProjectConfiguration{ScaleToZero: client.ProjectScaleToZeroConfiguration{
		BaseBranches:  client.ScaleToZeroConfiguration{Enabled: false, InactivityPeriodMinutes: 30},
		ChildBranches: client.ScaleToZeroConfiguration{Enabled: false, InactivityPeriodMinutes: 30},
	}}
	plan := projectResourceModel{
		BaseBranchScaleToZeroEnabled:       types.BoolUnknown(),
		BaseBranchInactivityPeriodMinutes:  types.Int64Unknown(),
		ChildBranchScaleToZeroEnabled:      types.BoolValue(true),
		ChildBranchInactivityPeriodMinutes: types.Int64Value(15),
	}
	merged := mergeProjectConfiguration(plan, current)
	if merged.ScaleToZero.BaseBranches.Enabled || merged.ScaleToZero.BaseBranches.InactivityPeriodMinutes != 30 {
		t.Fatalf("base branch defaults were changed: %#v", merged.ScaleToZero.BaseBranches)
	}
	if !merged.ScaleToZero.ChildBranches.Enabled || merged.ScaleToZero.ChildBranches.InactivityPeriodMinutes != 15 {
		t.Fatalf("child branch overrides were not applied: %#v", merged.ScaleToZero.ChildBranches)
	}
}

func TestBranchMatchesPlanIgnoresSetOrder(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	parameters, diags := types.MapValueFrom(ctx, types.StringType, map[string]string{"work_mem": "16MB"})
	if diags.HasError() {
		t.Fatal(diags)
	}
	libraries, diags := types.SetValueFrom(ctx, types.StringType, []string{"pg_cron", "pg_stat_statements"})
	if diags.HasError() {
		t.Fatal(diags)
	}
	storage := int64(20)
	branch := &client.Branch{
		Name: "main", Description: "Primary", ScaleToZero: client.ScaleToZeroConfiguration{Enabled: true, InactivityPeriodMinutes: 30},
		Configuration: client.ClusterConfiguration{
			Image: "postgres:17.8", InstanceType: "xata.small", Replicas: 1, Storage: &storage,
			PostgresConfigurationParameters: map[string]string{"work_mem": "16MB"},
			PreloadLibraries:                []string{"pg_stat_statements", "pg_cron"},
		},
	}
	plan := branchResourceModel{
		Name: types.StringValue("main"), Description: types.StringValue("Primary"), Image: types.StringValue("postgres:17.8"),
		InstanceType: types.StringValue("xata.small"), Replicas: types.Int64Value(1), Storage: types.Int64Value(20),
		ScaleToZeroEnabled: types.BoolValue(true), ScaleToZeroInactivityMinutes: types.Int64Value(30),
		PostgresConfigurationParameters: parameters, PreloadLibraries: libraries,
	}
	if !branchMatchesPlan(ctx, branch, plan) {
		t.Fatal("expected branch to match plan")
	}
}

func TestBranchUpdateOnlyIncludesChangedFields(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	parameters, diags := types.MapValueFrom(ctx, types.StringType, map[string]string{"work_mem": "16MB"})
	if diags.HasError() {
		t.Fatal(diags)
	}
	libraries, diags := types.SetValueFrom(ctx, types.StringType, []string{"pg_stat_statements"})
	if diags.HasError() {
		t.Fatal(diags)
	}
	state := branchResourceModel{
		Name: types.StringValue("main"), Description: types.StringValue("Before"),
		InstanceType: types.StringValue("xata.small"), Replicas: types.Int64Value(0), Storage: types.Int64Value(20),
		ScaleToZeroEnabled: types.BoolValue(true), ScaleToZeroInactivityMinutes: types.Int64Value(15),
		PostgresConfigurationParameters: parameters, PreloadLibraries: libraries,
	}
	plan := state
	plan.Description = types.StringValue("After")
	plan.ScaleToZeroInactivityMinutes = types.Int64Value(20)

	input, diagnostics := branchUpdateFromModels(ctx, plan, state)
	if diagnostics.HasError() {
		t.Fatal(diagnostics)
	}
	if input.Description == nil || *input.Description != "After" {
		t.Fatalf("description update = %#v", input.Description)
	}
	if input.ScaleToZero == nil || input.ScaleToZero.InactivityPeriodMinutes != 20 {
		t.Fatalf("scale-to-zero update = %#v", input.ScaleToZero)
	}
	if input.Name != nil || input.Replicas != nil || input.Storage != nil || input.InstanceType != nil ||
		input.PostgresConfigurationParameters != nil || input.PreloadLibraries != nil || input.Image != nil {
		t.Fatalf("unchanged fields leaked into update payload: %#v", input)
	}
}
