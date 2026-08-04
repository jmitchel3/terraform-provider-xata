---
page_title: "xata_regions Data Source - Xata"
---

# xata_regions

Lists deployment regions available to an organization.

```terraform
data "xata_regions" "available" {
  organization_id = var.organization_id
}
```

Each item in `regions` exports `id`, `provider`, `public_access`, `backups_enabled`, and `organization_id` when the region is organization-specific.
