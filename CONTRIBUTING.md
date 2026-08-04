# Contributing

Thanks for helping improve the Xata Terraform provider.

## Development workflow

1. Install Go 1.25 or later and Terraform 1.0 or later.
2. Fork the repository and create a focused branch.
3. Run `make test` and `make build` before opening a pull request.
4. Add unit tests for client behavior and regression tests for bug fixes.
5. Update `docs/` and `examples/` when changing a public schema.

Keep pull requests small where practical. Do not include API keys, connection strings, Terraform state, or other credentials in issues, fixtures, logs, or commits.

## API changes

The canonical API description is Xata's [OpenAPI specification](https://api.xata.tech/openapi.json). When adding an endpoint:

- Keep all HTTP behavior in `internal/client`.
- Treat `404 Not Found` as removal during resource refresh.
- Mark write-only or one-time secrets as sensitive.
- Implement import when the remote API can reconstruct useful state.
- Preserve Xata API constraints, including separate branch image upgrades.

## Reporting bugs

Include the Terraform version, provider version, configuration with secrets removed, and the smallest reproducible example. Follow [SECURITY.md](SECURITY.md) for vulnerabilities.
