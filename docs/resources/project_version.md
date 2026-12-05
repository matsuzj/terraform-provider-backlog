# backlog_project_version

A version or milestone belongs to the project identified by `project_id`. Changing the project replaces the resource. The Add API lists all roles for this operation. [Backlog API](https://developer.nulab.com/ja/docs/backlog/api/2/add-version-milestone/)

## Example

```hcl
resource "backlog_project_version" "example" {
  project_id       = backlog_project.example.id
  name             = "Spring release"
  start_date       = "2027-03-01"
  release_due_date = "2027-03-31"
}
```

## Attributes

| Attribute | Type | Configuration |
|---|---|---|
| project_id | integer | Required |
| id | integer | Computed |
| name | string | Required |
| description | string | Optional, defaults from Backlog |
| start_date | date string | Optional, defaults from Backlog |
| release_due_date | date string | Optional, defaults from Backlog |
| archived | boolean | Optional, defaults from Backlog |
| observed_archived | boolean | Computed, last confirmed archive status |
| display_order | integer | Computed |

Dates use YYYY-MM-DD. Backlog applies the archive flag through an update after creating a version. If that update fails, Terraform keeps the new version ID and emits a warning. `archived` retains the requested setting and `observed_archived` is null until refresh. The next normal plan checks Backlog and schedules an in-place update if needed.

## Import

Find the project ID with [`backlog_projects`](../data-sources/projects.md). In [`backlog_project_versions`](../data-sources/project_versions.md), match the existing entry by name and use its numeric `id`. The example imports project 7, object 9. Declare the resource at the address shown, then run

```sh
terraform import backlog_project_version.example 7/9
terraform plan
```

Review the plan against the existing Backlog settings before applying changes.

## Changes and deletion

Edit the name, dates, description and archive flag in place. Changing the project replaces the version. Destroy deletes the version or milestone. To keep its history available as an archived version, set `archived = true`.
