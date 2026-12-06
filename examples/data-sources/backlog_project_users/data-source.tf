data "backlog_project_users" "example" {
  project_id = 7
}

output "users" {
  value = data.backlog_project_users.example.items
}
