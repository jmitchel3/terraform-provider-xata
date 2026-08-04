---
page_title: "xata_instance_types Data Source - Xata"
---

# xata_instance_types

Lists compute instance types and current prices available in a region.

```terraform
data "xata_instance_types" "available" {
  organization_id = var.organization_id
  region          = "us-east-1"
}
```

Each item exports `name`, `vcpus`, `ram`, `hourly_rate`, `storage_monthly_rate`, and `region`.
