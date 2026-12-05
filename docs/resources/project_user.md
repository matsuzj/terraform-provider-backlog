# backlog_project_user

Direct project membership belongs to the project identified by `project_id`. Changing the project replaces the resource. A space or project administrator can add a direct member. [Backlog API](https://developer.nulab.com/ja/docs/backlog/api/2/add-project-user/)

## Example

```hcl
resource "backlog_project_user" "example" {
  project_id = backlog_project.example.id
  user_id    = 123
}
```

## Attributes

| Attribute | Type | Configuration |
|---|---|---|
| project_id | integer | Required |
| id | integer | Computed |
| user_id | integer | Required |

## Import

Find the project ID with [`backlog_projects`](../data-sources/projects.md). In [`backlog_project_users`](../data-sources/project_users.md), match the existing entry by name and use its numeric `id`. The example imports project 7, object 123. Declare the resource at the address shown, then run

```sh
terraform import backlog_project_user.example 7/123
terraform plan
```

Review the plan against the existing Backlog settings before applying changes.

## Changes and deletion

Changing either ID replaces the membership. Destroy removes the direct assignment. Users may retain access through a team. The object ID for import is the numeric Backlog user ID.
