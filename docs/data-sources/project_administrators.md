# backlog_project_administrators Data Source

Lists users with administrator privileges in the project. Each ID is a Backlog user ID.

## Example Usage

```hcl
data "backlog_project_administrators" "example" {
  project_id = 7
}

output "administrators" {
  value = data.backlog_project_administrators.example.items
}
```

## Argument Reference

- `project_id` (Number, Required) Positive numeric ID of the Backlog project.

## Attribute Reference

- `items` (List of Objects) Matching entries. Each entry contains the following attributes.
  - `id` (Number) The Backlog ID of the entry.
  - `name` (String) The display name of the entry.
