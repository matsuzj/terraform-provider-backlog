data "backlog_project_administrators" "example" {
  project_id = 7
}

output "administrators" {
  value = data.backlog_project_administrators.example.items
}
