---
page_title: "xata_branch Resource - Xata"
description: |-
  Manages a Xata PostgreSQL branch.
---

# xata_branch

Manages a PostgreSQL branch. A branch can be a base cluster with a custom configuration or an instant copy-on-write child of another branch.

Destroying a branch permanently deletes its branch-local data.

## Base Branch

```terraform
resource "xata_branch" "main" {
  organization_id = var.organization_id
  project_id      = xata_project.app.id
  name            = "main"
  description     = "Production branch"

  region        = "us-east-1"
  image         = "postgres:17.7"
  instance_type = "xata.small"
  replicas      = 1
  storage       = 20

  scale_to_zero_enabled            = false
  scale_to_zero_inactivity_minutes = 30

  postgres_configuration_parameters = {
    log_min_duration_statement = "500ms"
  }

  preload_libraries = ["pg_stat_statements"]
}
```

Use the `xata_regions`, `xata_instance_types`, and `xata_images` data sources to discover values available to your organization.

## Child Branch

```terraform
resource "xata_branch" "preview" {
  organization_id = var.organization_id
  project_id      = xata_project.app.id
  name            = "pr-123"
  parent_id       = xata_branch.main.id

  scale_to_zero_enabled            = true
  scale_to_zero_inactivity_minutes = 15
}
```

Xata inherits the parent's initial data and configuration. After creation, configurable compute fields can be managed independently on the child.

## Schema

### Required

- `organization_id` (String, Forces replacement) Organization ID.
- `project_id` (String, Forces replacement) Project ID.
- `name` (String) Branch name.

### Optional

- `description` (String) Description of up to 50 characters.
- `parent_id` (String, Forces replacement) Parent branch ID. When omitted, `region`, `image`, and `instance_type` are required.

### Optional and computed

- `region` (String, Forces replacement) Deployment region.
- `image` (String) PostgreSQL image. Xata permits compatible minor-version upgrades, not downgrades or major-version changes.
- `instance_type` (String) Xata compute instance type.
- `replicas` (Number) Replica count from 0 through 4.
- `storage` (Number) Storage limit in GiB. Xata permits increases only.
- `scale_to_zero_enabled` (Boolean) Whether the branch hibernates after inactivity.
- `scale_to_zero_inactivity_minutes` (Number) Inactivity period in minutes.
- `postgres_configuration_parameters` (Map of String) PostgreSQL configuration values.
- `preload_libraries` (Set of String) Libraries and extensions to preload.

### Read-only

- `id` (String) Branch ID.
- `public_access` (Boolean) Whether the region exposes public data-plane access.
- `backups_enabled` (Boolean) Whether backups are available in the region.
- `status` (String) Cluster status.
- `status_type` (String) Structured health type.
- `instance_count` (Number) Total instance count.
- `instance_ready_count` (Number) Ready instance count.
- `created_at` (String) Creation timestamp.
- `updated_at` (String) Last update timestamp.

## Import

```shell
terraform import xata_branch.main organization-id/project-id/branch-id
```
