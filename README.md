# Terraform Provider for Backlog

Terraform Plugin Framework provider for declaratively managing [Nulab Backlog](https://backlog.com/) configuration.

The Terraform Registry source address for this community provider is `matsuzj/backlog`.

The provider authenticates over HTTPS with the `Backlog-API-Key` header. Use the final space URL directly. The client stops at redirects.

## Documentation

| Configure | Managed resources |
|---|---|
| Project identity and features | [`backlog_project`](docs/resources/project.md) |
| Membership and permissions | [`backlog_project_user`](docs/resources/project_user.md), [`backlog_project_administrator`](docs/resources/project_administrator.md), [`backlog_project_team`](docs/resources/project_team.md) |
| Issue forms and templates | [`backlog_issue_type`](docs/resources/issue_type.md), [`backlog_custom_field`](docs/resources/custom_field.md) |
| Workflow | [`backlog_project_status`](docs/resources/project_status.md), [`backlog_project_status_order`](docs/resources/project_status_order.md) |
| Planning and classification | [`backlog_project_category`](docs/resources/project_category.md), [`backlog_project_version`](docs/resources/project_version.md) |
| External integrations | [`backlog_webhook`](docs/resources/webhook.md), [Slack and CI examples](examples/integrations/README.md) |

**Look up existing settings.** Find a [project by ID or key](docs/data-sources/project.md), [list projects](docs/data-sources/projects.md), [find IDs for project settings](docs/guides/project_collections.md), look up a [user by ID or login ID](docs/data-sources/user.md) or a [team by ID or name](docs/data-sources/team.md), list the space's [users](docs/data-sources/users.md) and [teams](docs/data-sources/teams.md) to add to a project, or [list Git repositories](docs/data-sources/git_repositories.md).

**Combine resources.** Follow the [project management guide](docs/guides/project-management.md) to grant a member administrator privileges or insert a review status into a workflow. Each resource page includes an import example. The [API mapping](docs/guides/api-mapping.md) lists the Backlog operations used by the provider.

See the [complete project example](examples/complete/) for a new project. For an existing project, follow the [import guide](docs/guides/importing-existing-project.md) and [import example](examples/import-existing-project/).

## Requirements

- Go 1.26.5 or later
- Terraform CLI 1.17.3 is tested in CI. The latest Terraform release is also tested but allowed to fail. Other Terraform 1.x releases that support plugin protocol v6 may work but are not tested.
- A Backlog administrator API key for project create/delete; project administrators can update projects

## Usage

```hcl
terraform {
  required_providers {
    backlog = {
      source = "matsuzj/backlog"
    }
  }
}

provider "backlog" {
  base_url = var.backlog_base_url
  api_key  = var.backlog_api_key
}

resource "backlog_project" "example" {
  project_key = "EXAMPLE"
  name        = "Example Project"
}
```

Credentials can instead be supplied through environment variables. Explicit provider configuration takes precedence.

```shell
export BACKLOG_BASE_URL="https://example.backlog.com"
export BACKLOG_API_KEY="..."
```

Avoid committing API keys to Terraform configuration. `api_key` is marked sensitive, is never sent in a URL, and is not included in client errors. Terraform sensitive values still need normal secret-management controls.

## Import

Import uses the stable numeric Backlog project ID, not the mutable project key.

```shell
terraform import backlog_project.example 12345
```

## Local development

```shell
go build -o terraform-provider-backlog
go test ./...
go vet ./...
```

To use a locally built provider, configure a Terraform CLI development override:

```hcl
provider_installation {
  dev_overrides {
    "matsuzj/backlog" = "/absolute/path/to/terraform-provider-backlog"
  }
  direct {}
}
```

Then run Terraform with `TF_CLI_CONFIG_FILE` pointing to that file. Development overrides are not used for `terraform init`.

### Generating documentation

```shell
go generate ./...
```

This runs tfplugindocs through `tools/generate.go` and rebuilds `docs/` from `templates/`, `examples/` and the schema descriptions. tfplugindocs uses the `terraform` found on `PATH`. If `terraform` is not on `PATH`, tfplugindocs downloads the latest Terraform release instead, so install Terraform first; this repository does not pass `--tf-version`. Do not edit `docs/` by hand; change `templates/` or the schema descriptions instead. The pinned CI job runs `go generate ./...` and fails if `docs/` differs from the committed files or contains untracked files.

## Design decisions and constraints

- The Project API does not expose a project description, so this provider does not invent a `description` attribute.
- Backlog officially supports updating a project key. The resource updates `project_key` in place while retaining the numeric ID.
- Optional project settings are `Optional + Computed`: omitted values come from Backlog, preventing provider-owned defaults from drifting from server defaults.
- A project configured as `archived = true` is created and then archived because Add Project does not accept `archived`.
- Read removes a project from Terraform state when Backlog returns 404. Delete treats 404 as success.
- Automatic retries are limited to GET requests receiving 429 or 5xx. Mutations are not retried because Backlog does not document an idempotency key and replay could duplicate operations.
- Calls made by one provider client are serialized, following Backlog's per-user rate-limit guidance. On 429, `X-RateLimit-Reset` is honored when present.
- OAuth is intentionally outside Phase 1.

See [Backlog API mapping](docs/guides/api-mapping.md), [resource documentation](docs/resources/project.md), and [data source documentation](docs/data-sources/project.md).

## Testing

`go test ./...` runs without a Backlog account. It uses `httptest.Server` for the HTTP client and Terraform Plugin Testing for real Terraform plan/apply/refresh/import lifecycles against a mock API.

The [test workflow](.github/workflows/test.yml) runs on every push to `main` and on pull requests. The `test (pinned)` job runs `go mod tidy -diff`, `go build ./...`, `go vet ./...`, `go generate ./...` followed by a check that `docs/` has no differences and no untracked files, a run of `terraform validate` on the resource, data source, provider and integration examples (`tools/validate-examples.sh`), and `go test ./...` with a pinned Terraform CLI version; if it fails, the whole workflow fails. The `test (latest)` job runs `go test ./...` with the latest Terraform CLI and is allowed to fail. It skips `go mod tidy -diff`, `go build ./...`, and `go vet ./...` because they do not depend on the Terraform CLI version and already run in the `test (pinned)` job, and it skips the docs generation and check, which run only with the pinned CLI; the `test (latest)` job runs the same `go test ./...` only to check compatibility with the latest CLI.

The pinned Terraform CLI version is not updated automatically. If `test (latest)` fails, investigate the cause and either fix the provider or record in an issue why the pinned version stays. When a new minor version is released and `test (latest)` passes, open a pull request by hand that bumps the pinned version. That pull request changes only the pinned version in `test.yml` and the matching Terraform version in Requirements, and includes no other changes.

Renovate opens weekly pull requests for Go module and GitHub Actions updates. The Terraform CLI version pinned in the test workflow is excluded from Renovate and continues to be bumped only by that hand-made pull request.

The test suite covers authentication headers, form encoding, create/read/update/delete, mutable project keys, import, data-source lookup, error classification, 404 state removal, safe retry behavior, environment fallback, and credential redaction from errors.

Real-space verification remains necessary for server defaults, account-plan feature availability, roles, rate-limit timing, and propagation timing. Do not run destructive tests against a production space.

### Live acceptance tests

The `TestAcc*` tests in `internal/provider/acceptance_test.go` create, update, import and destroy real projects and their settings. Run them only against a dedicated verification space. Never run them against a production space. Every run requires explicit approval from Yusuke (repository owner) beforehand.

| Variable | Required | Meaning |
|---|---|---|
| `TF_ACC` | Yes | Enables Terraform acceptance tests. |
| `BACKLOG_ACC_BASE_URL` | Yes | HTTPS URL of the verification space. |
| `BACKLOG_ACC_API_KEY` | Yes | API key of a space administrator in the verification space. |
| `BACKLOG_ACC_USER_ID` | No | Numeric ID of an existing test user, other than the API key's owner. The user must be a normal user (`roleType` 2); otherwise the `backlog_project_administrator` test fails with HTTP 400. Without it, the `backlog_project_user` and `backlog_project_administrator` tests are skipped. |
| `BACKLOG_ACC_TEAM_ID` | No | Numeric ID of an existing test team. Without it, the `backlog_project_team` test is skipped. |

Export `BACKLOG_ACC_BASE_URL`, `BACKLOG_ACC_API_KEY` and any optional variables in your shell without writing the key on the command line (for example, load it from a password manager), then run:

```shell
TF_ACC=1 go test ./internal/provider/... -run '^TestAcc' -count=1 -v -timeout 60m
```

`-count=1` disables the test result cache, so that a rerun with the same arguments cannot report a cached pass without checking Backlog.

Before running these tests, unset every environment variable whose name starts with `TF_LOG` or `TF_ACC_LOG` (this does not include `TF_ACC` itself), such as `TF_LOG`, `TF_LOG_PATH`, `TF_LOG_PATH_MASK`, `TF_LOG_SDK_PROTO_DATA_DIR` and `TF_ACC_LOG_PATH`. `TF_LOG_PATH_MASK` and `TF_ACC_LOG_PATH` turn on trace logging by default, and `TF_LOG_SDK_PROTO_DATA_DIR` writes the raw provider configuration, including the API key, to disk even when `TF_LOG` is not set, so the administrator's API key could be left in plain text in logs or files. Also do not set `TF_ACC_PERSIST_WORKING_DIR`, because it keeps the generated Terraform configuration, which contains the API key.

Creating and deleting projects requires the API key of a space administrator.

The tests never read `BACKLOG_BASE_URL` or `BACKLOG_API_KEY`, even when they are set. PreCheck sets both to empty strings for the rest of each test; the provider treats an empty variable the same as an unset one, so if credentials are missing from a provider configuration, the provider stops with an error before calling the API. The provider configuration always passes `base_url` and `api_key` from the `BACKLOG_ACC_*` variables. These values are embedded in the Terraform configuration, where `${` and `%{` start template sequences; an evaluated sequence could turn the value into null and let the provider fall back to `BACKLOG_BASE_URL` or `BACKLOG_API_KEY`. For that reason, PreCheck rejects a `BACKLOG_ACC_BASE_URL` or `BACKLOG_ACC_API_KEY` value that contains `${` or `%{`, and the error names only the variable, not its value. Tests that need `BACKLOG_ACC_USER_ID` or `BACKLOG_ACC_TEAM_ID` are skipped before they reach PreCheck when that variable is not set. If `BACKLOG_ACC_BASE_URL` or `BACKLOG_ACC_API_KEY` is missing, each test that reaches PreCheck stops there before calling the API. Without `TF_ACC`, `go test ./...` skips these tests.

**Cleanup.** Test projects use keys starting with `TFACC_` and names starting with `tfacc-`. Each test checks that its project returns 404 after destroy. If a run fails and leaves a project behind, delete it by hand in the verification space: open **Project settings → Delete project** in the Backlog web UI, or send `DELETE /api/v2/projects/{projectIdOrKey}` with the `Backlog-API-Key` header. Delete only projects whose key starts with `TFACC_`. Send the API key in the `Backlog-API-Key` header, never in the URL, for example:

```shell
# Replace TFACC_XYZ with the key of the leftover project. The key must start with TFACC_.
curl -sS -X DELETE -H "Backlog-API-Key: $BACKLOG_ACC_API_KEY" "$BACKLOG_ACC_BASE_URL/api/v2/projects/TFACC_XYZ"
```

**Read-only checks before a release.** This is a manual procedure, not test code. With Yusuke's explicit approval before each run, use only GET requests against the verification space to confirm:

- whether `/api/v2/users` caps the number of users returned and whether it supports paging;
- how `/api/v2/teams` handles `count` and `offset`;
- whether a project administrator's API key can call both endpoints; for this check, use a project administrator's API key instead of the space administrator's key in `BACKLOG_ACC_API_KEY`, keeping the same `Backlog-API-Key` header form as in the example below and replacing only the key;
- whether the results differ from the current implementation or documentation; if they do, open a separate issue.

Send the API key in the `Backlog-API-Key` header, never in the URL, for example:

```shell
curl -sS -H "Backlog-API-Key: $BACKLOG_ACC_API_KEY" "$BACKLOG_ACC_BASE_URL/api/v2/users"
curl -sS -H "Backlog-API-Key: $BACKLOG_ACC_API_KEY" "$BACKLOG_ACC_BASE_URL/api/v2/teams?count=100&offset=0"
```

Record the results in an issue or pull request.

## Release and Registry publication

### One-time setup

1. Create an RSA GPG signing key and register its ASCII-armored public key in Terraform Registry under **User Settings → Signing Keys**.
2. Add the ASCII-armored private key as the `GPG_PRIVATE_KEY` GitHub Actions secret and its passphrase as `PASSPHRASE`.
3. Only once, after the first tag push under **Each release** has published a GitHub Release, use **Publish → Provider** in Terraform Registry to select the repository. Future GitHub Releases are picked up through the Registry webhook.

### Each release

1. Before pushing the tag, date the release's section in [CHANGELOG.md](CHANGELOG.md) (for example, change `Unreleased` in its heading to `YYYY-MM-DD`), move the entries under the Unreleased section into it, and include this change in the release commit. GoReleaser does not write the release notes because the changelog is disabled in `.goreleaser.yml`, so after GoReleaser creates the GitHub Release, use that CHANGELOG.md section as the Release body.
2. Push the release commit to `main`.
3. Confirm that the test workflow passes on that commit. See [Testing](#testing).
4. Push a semantic version tag such as `v0.1.0`. The tag must match `v[0-9]*`, the tag pattern that triggers the release workflow. The [release workflow](.github/workflows/release.yml) runs GoReleaser to publish the provider ZIPs, Protocol v6 manifest, checksums, and detached GPG signature on GitHub Releases.

[HashiCorp's provider publication guide](https://developer.hashicorp.com/terraform/registry/providers/publishing) covers signing key setup and troubleshooting.

## License

MIT. See [LICENSE](LICENSE).
