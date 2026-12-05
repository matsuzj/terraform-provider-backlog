# backlog_custom_field

An issue custom field definition belongs to the project identified by `project_id`. Changing the project replaces the resource. A space or project administrator can create a field. [Backlog API](https://developer.nulab.com/ja/docs/backlog/api/2/add-custom-field/)

## Example

```hcl
resource "backlog_custom_field" "example" {
  project_id = backlog_project.example.id
  name       = "Platform"
  type_id    = 5
  items      = ["Desktop", "Mobile"]
}
```

## Attributes

| Attribute | Type | Configuration |
|---|---|---|
| project_id | integer | Required |
| id | integer | Computed |
| type_id | integer | Required |
| name | string | Required |
| description | string | Optional, defaults from Backlog |
| required | boolean | Optional, defaults from Backlog |
| applicable_issue_types | set of integers | Optional, defaults from Backlog |
| number_min | number | Optional, defaults from Backlog |
| number_max | number | Optional, defaults from Backlog |
| initial_value | number | Optional, defaults from Backlog |
| unit | string | Optional, defaults from Backlog |
| date_min | date string | Optional, defaults from Backlog |
| date_max | date string | Optional, defaults from Backlog |
| initial_date | date string | Optional, defaults from Backlog |
| initial_shift | integer | Optional, defaults from Backlog |
| initial_value_type | integer | Optional, defaults from Backlog |
| items | list of strings | Optional, defaults from Backlog |
| allow_input | boolean | Optional, defaults from Backlog |
| allow_add_item | boolean | Optional, defaults from Backlog |

Backlog field types are text (1), sentence (2), number (3), date (4), single list (5), multiple list (6), checkbox (7), and radio (8). Changing type replaces the field. Number fields accept number_min, number_max, initial_value and unit. Date fields accept date_min, date_max, initial_value_type, initial_date and initial_shift. List fields accept ordered item names, allow_input and allow_add_item. applicable_issue_types holds numeric issue type IDs.

Set `applicable_issue_types` or `items` to `[]` to request clearing the collection. Omit the attribute to accept the value supplied by Backlog.

## Import

Find the project ID with [`backlog_projects`](../data-sources/projects.md). In [`backlog_project_custom_fields`](../data-sources/project_custom_fields.md), match the existing entry by name and use its numeric `id`. The example imports project 7, object 9. Declare the resource at the address shown, then run

```sh
terraform import backlog_custom_field.example 7/9
terraform plan
```

Review the plan against the existing Backlog settings before applying changes.

## Changes and deletion

Changing the project or field type replaces the definition. Review any replacement carefully if issues already use this field. Destroy deletes the field definition.
