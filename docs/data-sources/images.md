---
page_title: "xata_images Data Source - Xata"
---

# xata_images

Lists PostgreSQL images available to an organization, optionally filtered by region.

```terraform
data "xata_images" "available" {
  organization_id = var.organization_id
  region          = "us-east-1"
}
```

Each item exports `name`, `major_version`, `full_version`, and `regions`.
