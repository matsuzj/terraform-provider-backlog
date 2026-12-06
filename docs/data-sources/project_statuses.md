# backlog_project_statuses Data Source

Lists the built-in and custom statuses available in the project.

## Example Usage

```hcl
data "backlog_project_statuses" "example" {
  project_id = 7
}

output "statuses" {
  value = data.backlog_project_statuses.example.items
}
```

## Argument Reference

- `project_id` (Number, Required) Positive numeric ID of the Backlog project.

## Attribute Reference

- `items` (List of Objects) Matching entries. Each entry contains the following attributes.
  - `id` (Number) The Backlog ID of the entry.
  - `name` (String) The display name of the entry.
