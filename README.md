# CloudLab Works provider

A read-only Terraform and OpenTofu provider for the [CloudLab Works API](https://api.cloudlabworks.dev/openapi.json). The first data source, `cloudlabworks_nc2_permissions`, returns publicly documented onboarding permission lists and their source provenance. It does not contact your cloud account or grant permissions.

| Cloud | Roles |
| --- | --- |
| AWS | `onboarding-user` |
| Azure | `nc2-app` |
| Google Cloud | `console-sa`, `nodes-sa` |

See [the working example](examples/nc2-permissions/main.tf). It reads all four roles and exposes the lists, count, source URL, and fetch time as plan outputs. No credentials are required. A lookup error fails the plan rather than returning stale data. The documented permission lists are reference material, not a check of an identity's effective permissions.

## Development

Run `go test ./...` and `go vet ./...`. Use a filesystem mirror for end-to-end testing of unreleased builds. The example uses the CLI's default registry.

## Install

The provider is published on the [Terraform Registry](https://registry.terraform.io/providers/cloudlabworks/cloudlabworks/latest) and the [OpenTofu Registry](https://search.opentofu.org/provider/cloudlabworks/cloudlabworks/latest) as `cloudlabworks/cloudlabworks`. Releases are signed. Documentation lives in [`docs/`](docs/index.md) and is rendered on both registries.
