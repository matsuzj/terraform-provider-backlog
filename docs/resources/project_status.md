# backlog_project_status

Defines a custom issue status in one project. Backlog allows up to eight custom statuses alongside the four built-in statuses. Creating a custom status requires a space administrator. [Backlog API](https://developer.nulab.com/ja/docs/backlog/api/2/add-status/)

## Example

```hcl
resource "backlog_project_status" "review" {
  project_id           = 7
  name                 = "In review"
  color                = "#868cb7"
  substitute_status_id = 2
}
```

## Attributes

| Attribute | Type | Configuration |
|---|---|---|
| `project_id` | integer | Required. Numeric project ID. |
| `name` | string | Required. Status label. |
| `color` | string | Required. Use a value from the status palette below. |
| `substitute_status_id` | integer | Required. ID of another status in this project that receives issues on deletion. |
| `id` | integer | Read-only. Custom status ID. |
| `display_order` | integer | Read-only. Position assigned by Backlog. |

Status colors are `#ea2c00`, `#e87758`, `#e07b9a`, `#868cb7`, `#3b9dbd`, `#4caf93`, `#b0be3c`, `#eda62a`, `#f42858` and `#393939`.

## Import

Find the project ID with [`backlog_projects`](../data-sources/projects.md). In [`backlog_project_statuses`](../data-sources/project_statuses.md), match the existing entry by name and use its numeric `id`. The example imports project 7, object 101. Declare the resource at the address shown, then run

```sh
terraform import backlog_project_status.review 7/101
terraform plan
```

The second import ID identifies the existing resource. Set `substitute_status_id` to a different ID in the same project. Review the plan and apply the configuration to record that destination in state before destroying the resource.

## Changes and deletion

Changing the name or color updates the status in place. Changing the project replaces it. Destroy moves issues using this status to `substitute_status_id` and deletes the custom status. Manage ordering with [`backlog_project_status_order`](project_status_order.md).
