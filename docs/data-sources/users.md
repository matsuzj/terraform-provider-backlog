# backlog_users Data Source

Lists the users in the Backlog space, not only the members of one project. Use it to find the numeric ID to pass to [`backlog_project_user`](../resources/project_user.md) or [`backlog_project_administrator`](../resources/project_administrator.md). To list only the direct members of one project, use [`backlog_project_users`](project_users.md).

The API key must belong to a space administrator or a project administrator. Otherwise Backlog returns HTTP 403 and the read fails with a permission error.

## Example Usage

```hcl
data "backlog_users" "example" {}

output "users" {
  value = data.backlog_users.example.items
}
```

## Add a user to a project by login ID

`backlog_project_user.user_id` takes the numeric `id`, not the string `user_id`.

```hcl
data "backlog_users" "all" {}

locals {
  alice = one([for u in data.backlog_users.all.items : u if u.user_id == "alice"])
}

resource "backlog_project_user" "alice" {
  project_id = 7
  user_id    = local.alice.id
}
```

## Argument Reference

This data source has no arguments.

## Attribute Reference

- `items` (List of Objects) Users in the space. Each entry contains the following attributes.
  - `id` (Number) Numeric Backlog user ID. Use this value for `user_id` on project membership resources.
  - `user_id` (String) Login user ID (Backlog `userId`).
  - `name` (String) Display name.

## Personal data

Only `id`, `user_id` and `name` are stored in Terraform state. Email addresses (`mailAddress`), Nulab account details, role type, language and last login time are not stored.

[Backlog user list API](https://developer.nulab.com/ja/docs/backlog/api/2/get-user-list/)
