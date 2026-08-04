---
page_title: "xata_organization Data Source - Xata"
---

# xata_organization

Looks up an organization by ID or exact name.

```terraform
data "xata_organization" "team" {
  name = "Platform"
}
```

Set exactly one of `id` or `name`. Both values are exported.
