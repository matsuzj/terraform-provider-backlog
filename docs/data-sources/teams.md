# backlog_teams Data Source

Lists the teams in the Backlog space, not only the teams assigned to one project. Use it to find the team ID to pass to [`backlog_project_team`](../resources/project_team.md). To list only the teams assigned to one project, use [`backlog_project_teams`](project_teams.md).

The API key must belong to a space administrator or a project administrator. Otherwise Backlog returns HTTP 403 and the read fails with a permission error.

## Example Usage

```hcl
data "backlog_teams" "example" {}

output "teams" {
  value = data.backlog_teams.example.items
}
```

## Add a team to a project by name

```hcl
data "backlog_teams" "all" {}

locals {
  engineering = one([for t in data.backlog_teams.all.items : t if t.name == "Engineering"])
}

resource "backlog_project_team" "engineering" {
  project_id = 7
  team_id    = local.engineering.id
}
```

## Argument Reference

This data source has no arguments.

## Attribute Reference

- `items` (List of Objects) Teams in the space. The provider reads 100 teams per request until a page has fewer than 100 teams. Each entry contains the following attributes.
  - `id` (Number) Numeric Backlog team ID. Use this value for `team_id` on `backlog_project_team`.
  - `name` (String) Team name.

## Personal data

Only `id` and `name` are stored in Terraform state. Team members (`members`), which include users' email addresses, are not stored.

[Backlog team list API](https://developer.nulab.com/ja/docs/backlog/api/2/get-list-of-teams/)
