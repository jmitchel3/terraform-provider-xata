---
page_title: "xata_project Resource - Xata"
description: |-
  Manages a Xata project.
---

# xata_project

Manages a Xata project. Projects are containers for PostgreSQL branches.

Destroying a project permanently deletes every branch and database it still contains. Model managed branches as dependent `xata_branch` resources so Terraform removes them first, and review imported or out-of-band branches before destroying a project.

## Example Usage

```terraform
resource "xata_project" "app" {
  organization_id = var.organization_id
  name            = "app"

  base_branch_scale_to_zero_enabled       = false
  base_branch_inactivity_period_minutes   = 30
  child_branch_scale_to_zero_enabled      = true
  child_branch_inactivity_period_minutes  = 15
}
```

## Schema

### Required

- `organization_id` (String, Forces replacement) Organization ID.
- `name` (String) Project name.

### Optional and computed

- `base_branch_scale_to_zero_enabled` (Boolean) Whether base branches hibernate after inactivity.
- `base_branch_inactivity_period_minutes` (Number) Minutes before inactive base branches hibernate.
- `child_branch_scale_to_zero_enabled` (Boolean) Whether child branches hibernate after inactivity.
- `child_branch_inactivity_period_minutes` (Number) Minutes before inactive child branches hibernate.

When these fields are omitted, Xata applies its organization defaults and the provider records the resolved values.

### Read-only

- `id` (String) Project ID.
- `created_at` (String) Creation timestamp.
- `updated_at` (String) Last update timestamp.

## Import

Import with the organization and project IDs:

```shell
terraform import xata_project.app organization-id/project-id
```
