resource "backlog_project_user" "example" {
  project_id = backlog_project.example.id
  user_id    = 123
}
