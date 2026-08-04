---
page_title: "xata_project Data Source - Xata"
---

# xata_project

Looks up a project by ID or exact name within an organization.

```terraform
data "xata_project" "app" {
  organization_id = var.organization_id
  name            = "app"
}
```

Set exactly one of `id` or `name`. The data source exports project timestamps and base/child scale-to-zero settings.
