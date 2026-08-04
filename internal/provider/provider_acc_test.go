package provider

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/jmitchel3/terraform-provider-xata/internal/client"
)

var testAccProtoV6ProviderFactories = map[string]func() (tfprotov6.ProviderServer, error){
	"xata": providerserver.NewProtocol6WithError(New("acceptance")()),
}

func TestAccProjectAndBranches(t *testing.T) {
	testAccPreCheck(t)

	projectName := fmt.Sprintf("tf-acc-%d", time.Now().UnixNano())
	initialConfig := testAccProjectAndBranchesConfig(projectName, "Acceptance initial", 15)
	updatedConfig := testAccProjectAndBranchesConfig(projectName, "Acceptance updated", 20)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckProjectDestroy,
		Steps: []resource.TestStep{
			{
				Config: initialConfig,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("xata_project.acceptance", "name", projectName),
					resource.TestCheckResourceAttr("xata_project.acceptance", "child_branch_scale_to_zero_enabled", "true"),
					resource.TestCheckResourceAttr("xata_branch.main", "name", "main"),
					resource.TestCheckResourceAttr("xata_branch.main", "description", "Acceptance initial"),
					resource.TestCheckResourceAttr("xata_branch.main", "replicas", "0"),
					resource.TestCheckResourceAttrSet("xata_branch.main", "status_type"),
					resource.TestCheckResourceAttr("xata_branch.dev", "name", "dev"),
					resource.TestCheckResourceAttrPair("xata_branch.dev", "parent_id", "xata_branch.main", "id"),
					resource.TestCheckResourceAttrSet("data.xata_branch_credentials.dev", "hostname"),
					resource.TestCheckResourceAttrSet("data.xata_branch_credentials.dev", "database"),
					resource.TestCheckResourceAttrSet("data.xata_branch_credentials.dev", "connection_string"),
				),
			},
			{
				Config: updatedConfig,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("xata_branch.main", "description", "Acceptance updated"),
					resource.TestCheckResourceAttr("xata_branch.main", "scale_to_zero_inactivity_minutes", "20"),
					resource.TestCheckResourceAttr("xata_branch.dev", "description", "Acceptance updated"),
					resource.TestCheckResourceAttr("xata_branch.dev", "scale_to_zero_inactivity_minutes", "20"),
				),
			},
			{
				Config:             updatedConfig,
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
			{
				ResourceName:      "xata_project.acceptance",
				ImportState:       true,
				ImportStateIdFunc: testAccCompositeImportID("xata_project.acceptance", "organization_id", "id"),
				ImportStateVerify: true,
			},
			{
				ResourceName:      "xata_branch.main",
				ImportState:       true,
				ImportStateIdFunc: testAccCompositeImportID("xata_branch.main", "organization_id", "project_id", "id"),
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"status", "status_type", "instance_count", "instance_ready_count", "updated_at",
				},
			},
			{
				ResourceName:      "xata_branch.dev",
				ImportState:       true,
				ImportStateIdFunc: testAccCompositeImportID("xata_branch.dev", "organization_id", "project_id", "id"),
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"status", "status_type", "instance_count", "instance_ready_count", "updated_at",
				},
			},
		},
	})
}

func testAccPreCheck(t *testing.T) {
	t.Helper()
	if os.Getenv("TF_ACC") == "" {
		t.Skip("set TF_ACC=1 to run Xata acceptance tests")
	}
	for _, environmentVariable := range []string{"XATA_API_KEY", "XATA_ORG_ID"} {
		if os.Getenv(environmentVariable) == "" {
			t.Fatalf("%s must be set for acceptance tests", environmentVariable)
		}
	}
}

func testAccProjectAndBranchesConfig(projectName, description string, inactivityMinutes int) string {
	return fmt.Sprintf(`
provider "xata" {}

data "xata_regions" "acceptance" {
  organization_id = %[1]q
}

locals {
  acceptance_region = data.xata_regions.acceptance.regions[0].id
}

data "xata_instance_types" "acceptance" {
  organization_id = %[1]q
  region          = local.acceptance_region
}

data "xata_images" "acceptance" {
  organization_id = %[1]q
  region          = local.acceptance_region
}

resource "xata_project" "acceptance" {
  organization_id = %[1]q
  name            = %[2]q

  child_branch_scale_to_zero_enabled      = true
  child_branch_inactivity_period_minutes = 15
}

resource "xata_branch" "main" {
  organization_id = %[1]q
  project_id      = xata_project.acceptance.id
  name            = "main"
  description     = %[3]q

  region        = local.acceptance_region
  image         = data.xata_images.acceptance.images[0].name
  instance_type = data.xata_instance_types.acceptance.instance_types[0].name
  replicas      = 0

  scale_to_zero_enabled            = true
  scale_to_zero_inactivity_minutes = %[4]d
}

resource "xata_branch" "dev" {
  organization_id = %[1]q
  project_id      = xata_project.acceptance.id
  name            = "dev"
  description     = %[3]q
  parent_id       = xata_branch.main.id

  scale_to_zero_enabled            = true
  scale_to_zero_inactivity_minutes = %[4]d
}

data "xata_branch_credentials" "dev" {
  organization_id = %[1]q
  project_id      = xata_project.acceptance.id
  branch_id       = xata_branch.dev.id
}
`, os.Getenv("XATA_ORG_ID"), projectName, description, inactivityMinutes)
}

func testAccCompositeImportID(resourceName string, attributeNames ...string) resource.ImportStateIdFunc {
	return func(state *terraform.State) (string, error) {
		resourceState, ok := state.RootModule().Resources[resourceName]
		if !ok {
			return "", fmt.Errorf("resource %s not found in Terraform state", resourceName)
		}
		importID := ""
		for _, attributeName := range attributeNames {
			value := resourceState.Primary.Attributes[attributeName]
			if value == "" {
				return "", fmt.Errorf("resource %s has no %s attribute", resourceName, attributeName)
			}
			if importID != "" {
				importID += "/"
			}
			importID += value
		}
		return importID, nil
	}
}

func testAccCheckProjectDestroy(state *terraform.State) error {
	apiClient, err := client.New(os.Getenv("XATA_API_KEY"), client.DefaultBaseURL, "acceptance")
	if err != nil {
		return err
	}
	for _, resourceState := range state.RootModule().Resources {
		if resourceState.Type != "xata_project" {
			continue
		}
		organizationID := resourceState.Primary.Attributes["organization_id"]
		projectID := resourceState.Primary.ID
		_, err := apiClient.GetProject(context.Background(), organizationID, projectID)
		if errors.Is(err, client.ErrNotFound) {
			continue
		}
		if err != nil {
			return fmt.Errorf("check project %s destruction: %w", projectID, err)
		}
		return fmt.Errorf("Xata project %s still exists after destroy", projectID)
	}
	return nil
}
