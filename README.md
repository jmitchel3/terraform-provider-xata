# Terraform Provider for Xata

Manage [Xata](https://xata.io/) PostgreSQL projects, copy-on-write branches, and scoped API keys with Terraform.

This repository targets Xata's current organization → project → branch control-plane API at `api.xata.tech`. It does not use the deprecated Xata Lite workspace/database REST API.

## Features

- Create and update Xata projects, including base- and child-branch scale-to-zero defaults.
- Create fully configured PostgreSQL base branches.
- Create instant copy-on-write child branches from an existing branch.
- Manage branch compute, replicas, storage, PostgreSQL parameters, preload libraries, and hibernation policy.
- Create organization API keys with optional scope, project, branch, and expiration restrictions.
- Discover organizations, projects, branches, sensitive PostgreSQL credentials, regions, instance types, and PostgreSQL images with data sources.
- Import existing projects, branches, and organization API keys.

## Example

```hcl
terraform {
  required_providers {
    xata = {
      source = "jmitchel3/xata"
    }
  }
}

provider "xata" {}

resource "xata_project" "app" {
  organization_id = var.xata_organization_id
  name            = "app"

  child_branch_scale_to_zero_enabled      = true
  child_branch_inactivity_period_minutes = 15
}

resource "xata_branch" "main" {
  organization_id = var.xata_organization_id
  project_id      = xata_project.app.id
  name            = "main"

  region        = "us-east-1"
  image         = "postgres:17.7"
  instance_type = "xata.micro"
  replicas      = 0
}

resource "xata_branch" "dev" {
  organization_id = var.xata_organization_id
  project_id      = xata_project.app.id
  name            = "dev"
  parent_id       = xata_branch.main.id
}
```

Set `XATA_API_KEY` before running Terraform:

```shell
export XATA_API_KEY="your-xata-api-key"
terraform init
terraform apply
```

See the [provider documentation](docs/index.md) and [complete example](examples/complete/main.tf).

## Development

Requirements:

- Go 1.25 or later
- Terraform 1.0 or later

```shell
make test
make build
```

Live acceptance tests create and destroy a project with base and child branches. Run them only against a disposable Xata organization:

```shell
export XATA_API_KEY="your-xata-api-key"
export XATA_ORG_ID="your-organization-id"
make test-acceptance
```

The GitHub `acceptance` workflow is manually dispatched and reads these values from the protected `xata-acceptance` environment.

To use a local build, add a Terraform CLI development override:

```hcl
provider_installation {
  dev_overrides {
    "jmitchel3/xata" = "/absolute/path/to/terraform-provider-xata/bin"
  }
  direct {}
}
```

Then run `make install` and use Terraform without running `terraform init` for the overridden provider.

## Status

The provider is an early open-source implementation. Its schemas are designed for forward compatibility, but breaking changes are possible before v1.0. Acceptance tests require a real Xata organization and are intentionally not run by the default unit test suite.

## Contributing

Contributions are welcome. Read [CONTRIBUTING.md](CONTRIBUTING.md) before opening a pull request.

## License

[MIT](LICENSE)
