---
page_title: "Find project settings by name and ID"
---

# Find project settings by name and ID

These data sources take one required input, a positive numeric `project_id`. Each returns a read-only `items` list. Each item contains a numeric `id` and a string `name`. Use the [project list](../data-sources/projects.md) to find the containing project's ID.

| Data source | What its IDs identify |
|---|---|
| [`backlog_project_users`](../data-sources/project_users.md) | Direct project members. Team-inherited access is excluded. |
| [`backlog_project_administrators`](../data-sources/project_administrators.md) | Project members who have an administrator grant. |
| [`backlog_project_teams`](../data-sources/project_teams.md) | Teams assigned to this project. |
| [`backlog_project_issue_types`](../data-sources/project_issue_types.md) | Issue types, including those with issue templates. |
| [`backlog_project_statuses`](../data-sources/project_statuses.md) | Built-in and custom issue statuses. |
| [`backlog_project_custom_fields`](../data-sources/project_custom_fields.md) | Issue custom field definitions. |
| [`backlog_project_categories`](../data-sources/project_categories.md) | Project categories. |
| [`backlog_project_versions`](../data-sources/project_versions.md) | Versions and milestones. |
| [`backlog_project_webhooks`](../data-sources/project_webhooks.md) | Project webhook subscriptions. |

`backlog_project_users` and `backlog_project_teams` only contain users and teams that are already in the project. To find the ID of a user or team to add, use the space-wide [`backlog_users`](../data-sources/users.md) and [`backlog_teams`](../data-sources/teams.md) data sources. They take no arguments. Pass the numeric `id` of an entry to `user_id` on [`backlog_project_user`](../resources/project_user.md) or `team_id` on [`backlog_project_team`](../resources/project_team.md). The string `user_id` in `backlog_users` is the login ID and is not accepted there.

```hcl
data "backlog_users" "all" {}

resource "backlog_project_user" "alice" {
  project_id = 7
  user_id    = one([for u in data.backlog_users.all.items : u.id if u.user_id == "alice"])
}
```

## Find an issue type for import

```hcl
data "backlog_project_issue_types" "existing" {
  project_id = 7
}

output "issue_types" {
  value = data.backlog_project_issue_types.existing.items
}
```

Run `terraform plan` to inspect the output. If the entry named Bug has ID 9, declare the [issue type resource](../resources/issue_type.md) and run the commands below. The address must match your resource block. The import argument combines the project ID and issue type ID.

```sh
terraform import backlog_issue_type.bug 7/9
terraform plan
```

For a [project administrator grant](../resources/project_administrator.md), the second number is the user ID. For the [status display order](../resources/project_status_order.md), the import argument is just the project ID.
