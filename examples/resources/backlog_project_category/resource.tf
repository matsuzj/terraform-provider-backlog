resource "backlog_project_category" "example" {
  project_id = backlog_project.example.id
  name       = "Operations"
}
