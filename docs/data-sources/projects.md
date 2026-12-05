# backlog_projects

Lists the Backlog projects visible to the provider credential. Match the project key to its numeric ID when preparing an import or setting `project_id` on a child resource.

## Example

```hcl
data "backlog_projects" "active" {
  archived = false
}

output "active_projects" {
  value = data.backlog_projects.active.projects
}
```

Run `terraform plan` to inspect the proposed output. For example, a result with `project_key = "APP"` and `id = 7` identifies project 7.

## Filters and results

| Attribute | Type | Behavior |
|---|---|---|
| `archived` | boolean | Optional. Use `true` for archived projects, `false` for active ones, or omit for both. |
| `all` | boolean | Optional. Backlog defaults to projects the user has joined. A space administrator can set this to `true` to include other projects. |
| `projects` | list of objects | Read-only. Each object has numeric `id`, string `project_key`, string `name` and boolean `archived`. An empty result is an empty list. |

To read the feature settings of one project, use the [individual project lookup](project.md). To find child object IDs, use the [project collections](../guides/project_collections.md). [Backlog project list API](https://developer.nulab.com/ja/docs/backlog/api/2/get-project-list/)
