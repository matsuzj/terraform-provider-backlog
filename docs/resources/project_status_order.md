# backlog_project_status_order

Sets the display order of all issue statuses in one project. Define one order resource per project. Updating the order requires a space administrator. [Backlog API](https://developer.nulab.com/ja/docs/backlog/api/2/update-order-of-status/)

## Example

```hcl
# This project has four built-in statuses and one custom review status.
resource "backlog_project_status_order" "workflow" {
  project_id = backlog_project_status.review.project_id
  status_ids = [1, 2, backlog_project_status.review.id, 3, 4]
}
```

## Attributes

| Attribute | Type | Configuration |
|---|---|---|
| `project_id` | integer | Required. Numeric project ID. |
| `status_ids` | list of integers | Required. Every built-in and custom status ID, exactly once, in the desired order. |

Keep Open first, Closed last and In Progress before Resolved. Include every status already in the project. The example references a [managed review status](project_status.md).

## Import

Find the numeric project ID with [`backlog_projects`](../data-sources/projects.md). Import the order using that ID alone. Use [`backlog_project_statuses`](../data-sources/project_statuses.md) to identify the statuses in the list. Declare the resource at the address shown, then run

```sh
terraform import backlog_project_status_order.workflow 7
terraform plan
```

Review the plan against the existing Backlog settings before applying changes.

## Changes and deletion

Changing the list reorders the existing statuses. Changing the project replaces the order resource. Destroy releases the order from Terraform management and preserves the last order in Backlog.
