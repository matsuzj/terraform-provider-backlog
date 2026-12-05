data "backlog_projects" "active" {
  archived = false
}

output "active_projects" {
  value = data.backlog_projects.active.projects
}
