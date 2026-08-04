---
page_title: "Provider: Xata"
description: |-
  Manage Xata PostgreSQL projects, branches, and API keys.
---

# Xata Provider

The Xata provider manages Xata's current PostgreSQL platform through the `api.xata.tech` control-plane API.

## Authentication

Create an API key in the Xata console or with the Xata CLI, then set it as an environment variable:

```shell
export XATA_API_KEY="your-xata-api-key"
```

The key needs the read/write scopes required by the resources in the configuration, such as `project:read`, `project:write`, `branch:read`, and `branch:write`.

## Example Usage

```terraform
terraform {
  required_providers {
    xata = {
      source  = "jmitchel3/xata"
      version = "~> 0.1"
    }
  }
}

provider "xata" {}
```

## Schema

### Optional

- `token` (String, Sensitive) Xata API key. Defaults to `XATA_API_KEY`.
- `endpoint` (String) Xata API endpoint. Defaults to `XATA_API_ENDPOINT`, then `https://api.xata.tech`. This is primarily useful for development and testing.
