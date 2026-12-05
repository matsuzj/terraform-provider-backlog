# backlog_project data source

Reads a project by exactly one of `id` or `project_key`.

```hcl
data "backlog_project" "by_key" {
  project_key = "EXAMPLE"
}

output "project_id" {
  value = data.backlog_project.by_key.id
}
```

```hcl
data "backlog_project" "by_id" {
  id = 12345
}
```

The returned attributes match the managed resource wherever possible.
