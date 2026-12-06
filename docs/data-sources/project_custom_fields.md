# backlog_project_custom_fields Data Source

Lists the custom fields defined for the project.

## Example Usage

```hcl
data "backlog_project_custom_fields" "example" {
  project_id = 7
}

output "custom_fields" {
  value = data.backlog_project_custom_fields.example.items
}
```

## Argument Reference

- `project_id` (Number, Required) Positive numeric ID of the Backlog project.

## Attribute Reference

- `items` (List of Objects) Matching entries. Each entry contains the following attributes.
  - `id` (Number) The Backlog ID of the entry.
  - `name` (String) The display name of the entry.
