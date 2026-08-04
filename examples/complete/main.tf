terraform {
  required_providers {
    xata = {
      source = "jmitchel3/xata"
    }
  }
}

provider "xata" {}

data "xata_images" "available" {
  organization_id = var.xata_organization_id
  region          = var.region
}

data "xata_instance_types" "available" {
  organization_id = var.xata_organization_id
  region          = var.region
}

resource "xata_project" "example" {
  organization_id = var.xata_organization_id
  name            = "terraform-example"

  child_branch_scale_to_zero_enabled     = true
  child_branch_inactivity_period_minutes = 15
}

resource "xata_branch" "main" {
  organization_id = var.xata_organization_id
  project_id      = xata_project.example.id
  name            = "main"

  region        = var.region
  image         = data.xata_images.available.images[0].name
  instance_type = data.xata_instance_types.available.instance_types[0].name
  replicas      = 0
}

resource "xata_branch" "dev" {
  organization_id = var.xata_organization_id
  project_id      = xata_project.example.id
  name            = "dev"
  parent_id       = xata_branch.main.id

  scale_to_zero_enabled            = true
  scale_to_zero_inactivity_minutes = 15
}

data "xata_branch_credentials" "dev" {
  organization_id = var.xata_organization_id
  project_id      = xata_project.example.id
  branch_id       = xata_branch.dev.id
}
