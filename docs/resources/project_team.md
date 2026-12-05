# backlog_project_team

Adds an existing Backlog team to a project. A space or project administrator can add the team. [Backlog API](https://developer.nulab.com/ja/docs/backlog/api/2/add-project-team/)

## Example

```hcl
resource "backlog_project_team" "engineering" {
  project_id = 7
  team_id    = 12
}
```

## Attributes

| Attribute | Type | Configuration |
|---|---|---|
| `project_id` | integer | Required. Numeric project ID. |
| `team_id` | integer | Required. Numeric ID of the existing team. |
| `id` | integer | Read-only. Same value as `team_id`. |

## Import

Find the project ID with [`backlog_projects`](../data-sources/projects.md). In [`backlog_project_teams`](../data-sources/project_teams.md), match the existing entry by name and use its numeric `id`. The example imports project 7, object 12. Declare the resource at the address shown, then run

```sh
terraform import backlog_project_team.engineering 7/12
terraform plan
```

Review the plan against the existing Backlog settings before applying changes.

## Changes and deletion

Changing either ID replaces the assignment. Destroy removes the team from the project. The team continues to exist in the space, and individual users may still have access through other memberships.
