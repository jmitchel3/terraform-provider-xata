---
page_title: "xata_branch Data Source - Xata"
---

# xata_branch

Looks up a branch by ID or exact name within a project.

```terraform
data "xata_branch" "main" {
  organization_id = var.organization_id
  project_id      = var.project_id
  name            = "main"
}
```

Set exactly one of `id` or `name`. The data source exports the same computed configuration and status attributes as the `xata_branch` resource.
