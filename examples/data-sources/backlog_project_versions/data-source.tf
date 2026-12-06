data "backlog_project_versions" "example" {
  project_id = 7
}

output "versions" {
  value = data.backlog_project_versions.example.items
}
