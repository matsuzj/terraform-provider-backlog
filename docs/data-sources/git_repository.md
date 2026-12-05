# backlog_git_repository Data Source

Looks up a Git repository in a Backlog project. Use [`backlog_git_repositories`](git_repositories.md) to list repositories in the project.

## Example Usage

```hcl
data "backlog_git_repository" "example" {
  project_id = 7
  name       = "example"
}
```

## Argument Reference

- `project_id` (Number, Required) Positive numeric ID of the Backlog project.
- `id` (Number, Optional) Positive numeric ID of the Git repository. The data source also returns this value.
- `name` (String, Optional) Repository name. The data source also returns this value.

Set exactly one of `id` and `name`.

## Attribute Reference

| Field | Value |
|---|---|
| `http_url` | HTTP(S) clone URL, when available |
| `ssh_url` | SSH clone URL, when available |
| `hook_configured` | Whether the repository has a Git webhook destination configured |

Terraform stores only the boolean for the Git webhook. Use [`backlog_webhook`](../resources/webhook.md) to manage project-level event subscriptions. [Backlog repository lookup API](https://developer.nulab.com/ja/docs/backlog/api/2/get-git-repository/)
