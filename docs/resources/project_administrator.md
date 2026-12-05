# backlog_project_administrator

Grants project administrator privileges to an existing project member. The API lists space administrator access for granting this role. [Backlog API](https://developer.nulab.com/ja/docs/backlog/api/2/add-project-administrator/)

## Example

```hcl
resource "backlog_project_administrator" "lead" {
  project_id = backlog_project_user.lead.project_id
  user_id    = backlog_project_user.lead.user_id
}

resource "backlog_project_user" "lead" {
  project_id = 7
  user_id    = 42
}
```

## Attributes

| Attribute | Type | Configuration |
|---|---|---|
| `project_id` | integer | Required. Numeric project ID. |
| `user_id` | integer | Required. Numeric Backlog user ID. |
| `id` | integer | Read-only. Same value as `user_id`. |

## Import

Find the project ID with [`backlog_projects`](../data-sources/projects.md). In [`backlog_project_administrators`](../data-sources/project_administrators.md), match the existing entry by name and use its numeric `id`. The example imports project 7, object 42. Declare the resource at the address shown, then run

```sh
terraform import backlog_project_administrator.lead 7/42
terraform plan
```

Review the plan against the existing Backlog settings before applying changes.

## Changes and deletion

Changing either ID replaces the grant. Destroy revokes the administrator role. Project membership is managed separately by [`backlog_project_user`](project_user.md).
