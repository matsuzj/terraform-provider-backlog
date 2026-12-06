# backlog_project_webhooks Data Source

Lists the project's webhook subscriptions.

## Example Usage

```hcl
data "backlog_project_webhooks" "example" {
  project_id = 7
}

output "webhooks" {
  value = data.backlog_project_webhooks.example.items
}
```

## Argument Reference

- `project_id` (Number, Required) Positive numeric ID of the Backlog project.

## Attribute Reference

- `items` (List of Objects) Matching entries. Each entry contains the following attributes.
  - `id` (Number) The Backlog ID of the entry.
  - `name` (String) The display name of the entry.
