---
page_title: "xata_organization_api_key Resource - Xata"
description: |-
  Manages an organization-scoped Xata API key.
---

# xata_organization_api_key

Creates and revokes an organization API key.

```terraform
resource "xata_organization_api_key" "ci" {
  organization_id = var.organization_id
  name            = "terraform-ci"
  expiry          = "2027-01-01T00:00:00Z"

  scopes   = ["project:read", "branch:read", "branch:write"]
  projects = [xata_project.app.id]
}

output "ci_xata_api_key" {
  value     = xata_organization_api_key.ci.token
  sensitive = true
}
```

The `token` is returned by Xata only during creation. It remains in Terraform state, so use an encrypted remote backend with restricted access. Changing a configurable attribute revokes and replaces the key.

## Schema

### Required

- `organization_id` (String, Forces replacement) Organization ID.
- `name` (String, Forces replacement) Key name.

### Optional

- `expiry` (String, Forces replacement) RFC 3339 expiration timestamp.
- `scopes` (Set of String, Forces replacement) API scopes.
- `projects` (Set of String, Forces replacement) Allowed project IDs.
- `branches` (Set of String, Forces replacement) Allowed branch IDs.

### Read-only

- `id` (String) Key ID.
- `preview` (String) Non-secret preview.
- `token` (String, Sensitive) One-time key token.
- `created_at` (String) Creation timestamp.
- `last_used` (String) Last-used timestamp.
- `created_by` (String) Creator user ID.
- `created_by_key` (String) Creator API key ID.

## Import

```shell
terraform import xata_organization_api_key.ci organization-id/api-key-id
```

Xata cannot return the token for an existing key, so imported keys have no usable `token` value. Replace an imported key if Terraform consumers need its token.
