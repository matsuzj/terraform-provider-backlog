data "backlog_project_statuses" "example" {
  project_id = 7
}

output "statuses" {
  value = data.backlog_project_statuses.example.items
}
