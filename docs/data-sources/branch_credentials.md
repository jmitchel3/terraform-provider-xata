---
page_title: "xata_branch_credentials Data Source - Xata"
---

# xata_branch_credentials

Retrieves PostgreSQL credentials for a branch. The provider token needs the `credentials:read` scope.

```terraform
data "xata_branch_credentials" "app" {
  organization_id = var.organization_id
  project_id      = xata_project.app.id
  branch_id       = xata_branch.main.id
}

output "database_url" {
  value     = data.xata_branch_credentials.app.connection_string
  sensitive = true
}
```

## Schema

### Required

- `organization_id` (String) Organization ID.
- `project_id` (String) Project ID.
- `branch_id` (String) Branch ID.

### Optional and computed

- `username` (String) Database username. Defaults to `xata`.

### Read-only

- `password` (String, Sensitive) Database password.
- `hostname` (String) Database hostname.
- `port` (Number) Database port.
- `database` (String) Database name.
- `connection_string` (String, Sensitive) PostgreSQL connection string. Xata does not add an `sslmode` parameter.

All data source values, including sensitive values, are stored in Terraform state. Use an encrypted remote backend with restricted access.
