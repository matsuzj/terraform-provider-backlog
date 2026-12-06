# backlog_project_users Data Source

Lists direct project members. Membership inherited through a team is excluded.

## Example Usage

```hcl
data "backlog_project_users" "example" {
  project_id = 7
}

output "users" {
  value = data.backlog_project_users.example.items
}
```

## Argument Reference

- `project_id` (Number, Required) Positive numeric ID of the Backlog project.

## Attribute Reference

- `items` (List of Objects) Matching entries. Each entry contains the following attributes.
  - `id` (Number) The Backlog ID of the entry.
  - `name` (String) The display name of the entry.
