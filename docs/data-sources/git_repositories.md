# backlog_git_repositories Data Source

Lists Git repositories in a Backlog project. Use [`backlog_git_repository`](git_repository.md) to look up one repository by ID or name.

## Example Usage

```hcl
data "backlog_git_repositories" "example" {
  project_id = 7
}
```

## Argument Reference

- `project_id` (Number, Required) Positive numeric ID of the Backlog project.

## Attribute Reference

- `repositories` (List of Objects) Repositories in the project. Each entry contains the following attributes.
  - `id` (Number) Repository ID.
  - `name` (String) Repository name.
  - `http_url` (String) HTTP(S) clone URL, when available.
  - `ssh_url` (String) SSH clone URL, when available.
  - `hook_configured` (Boolean) Whether the repository has a Git webhook destination configured.

[Backlog repository list API](https://developer.nulab.com/ja/docs/backlog/api/2/get-list-of-git-repositories/)
