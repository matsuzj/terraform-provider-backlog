# backlog_project_category

A project category belongs to the project identified by `project_id`. Changing the project replaces the resource. The Add API lists all roles for this operation. [Backlog API](https://developer.nulab.com/ja/docs/backlog/api/2/add-category/)

## Example

```hcl
resource "backlog_project_category" "example" {
  project_id = backlog_project.example.id
  name       = "Operations"
}
```

## Attributes

| Attribute | Type | Configuration |
|---|---|---|
| project_id | integer | Required |
| id | integer | Computed |
| name | string | Required |
| display_order | integer | Computed |

## Import

Find the project ID with [`backlog_projects`](../data-sources/projects.md). In [`backlog_project_categories`](../data-sources/project_categories.md), match the existing entry by name and use its numeric `id`. The example imports project 7, object 9. Declare the resource at the address shown, then run

```sh
terraform import backlog_project_category.example 7/9
terraform plan
```

Review the plan against the existing Backlog settings before applying changes.

## Changes and deletion

Rename a category in place. Changing the project replaces the category. Destroy deletes the category from the project.
