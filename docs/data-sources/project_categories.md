# backlog_project_categories Data Source

Lists the categories defined for the project.

## Example Usage

```hcl
data "backlog_project_categories" "example" {
  project_id = 7
}

output "categories" {
  value = data.backlog_project_categories.example.items
}
```

## Argument Reference

- `project_id` (Number, Required) Positive numeric ID of the Backlog project.

## Attribute Reference

- `items` (List of Objects) Matching entries. Each entry contains the following attributes.
  - `id` (Number) The Backlog ID of the entry.
  - `name` (String) The display name of the entry.
