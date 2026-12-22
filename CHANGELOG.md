# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.2.1] - 2026-12-22

### Added

- A migration guide for existing Backlog projects (`docs/guides/importing-existing-project.md`) covers ID lookup with the `backlog_project`, `backlog_user`, and `backlog_team` data sources, import ID formats for all 11 resources, `import` blocks, and configuration generation with `terraform plan -generate-config-out` (#45).
- Example templates in `examples/complete` and `examples/import-existing-project` are validated in CI by `tools/validate-examples.sh` (#45).

## [0.2.0] - 2026-12-22

### Added

- Data sources:
  - `backlog_user`: looks up a single Backlog user by exactly one of `id` or `user_id`. Only `id`, `user_id`, and `name` are stored in state.
  - `backlog_team`: looks up a single Backlog team by exactly one of `id` or `name`. Only `id` and `name` are stored in state.

## [0.1.1] - 2026-12-22

### Fixed

- `backlog_project` no longer panics on a nil pointer dereference if the archive update fails after project creation with `archived = true`. The provider saves the created project in Terraform state and instructs users to run `terraform untaint` followed by `terraform apply` to retry archiving.

### Changed

- Provider documentation now explains before the code example in `Example Usage` that the provider uses Terraform plugin protocol v6 and requires Terraform CLI 1.0 or later.
- The `api-mapping` guide no longer lists `Live acceptance tests` under `Not implemented`.

## [0.1.0] - 2026-12-07

### Added

- Provider configuration with `base_url` and `api_key` (sensitive). When omitted, they are read from the `BACKLOG_BASE_URL` and `BACKLOG_API_KEY` environment variables; explicit configuration takes precedence.
- API requests now send a `User-Agent` header of the form `terraform-provider-backlog/VERSION`.
- Resources:
  - `backlog_project`: manages project identity, features and archive status.
  - `backlog_project_user`: manages direct project membership.
  - `backlog_project_administrator`: grants project administrator privileges to an existing project member.
  - `backlog_project_team`: adds an existing Backlog team to a project.
  - `backlog_issue_type`: manages a project issue type and its prefilled summary and description.
  - `backlog_custom_field`: manages an issue custom field definition in a project.
  - `backlog_project_status`: defines a custom issue status in a project.
  - `backlog_project_status_order`: sets the display order of all issue statuses in a project.
  - `backlog_project_category`: manages a project category.
  - `backlog_project_version`: manages a project version or milestone.
  - `backlog_webhook`: manages a project webhook.
- Data sources:
  - `backlog_project`: reads a project by exactly one of `id` or `project_key`.
  - `backlog_projects`: lists the Backlog projects visible to the provider credential.
  - `backlog_git_repository`: looks up a Git repository in a Backlog project.
  - `backlog_git_repositories`: lists Git repositories in a Backlog project.
  - `backlog_users`: lists the users in the Backlog space.
  - `backlog_teams`: lists the teams in the Backlog space.
  - `backlog_project_users`: lists direct project members.
  - `backlog_project_administrators`: lists users with administrator privileges in the project.
  - `backlog_project_teams`: lists the teams assigned to the project.
  - `backlog_project_statuses`: lists the built-in and custom statuses available in the project.
  - `backlog_project_issue_types`: lists the project's issue types and their IDs.
  - `backlog_project_versions`: lists the project's versions and milestones.
  - `backlog_project_categories`: lists the categories defined for the project.
  - `backlog_project_custom_fields`: lists the custom fields defined for the project.
  - `backlog_project_webhooks`: lists the project's webhook subscriptions.
