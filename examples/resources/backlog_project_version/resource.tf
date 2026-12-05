resource "backlog_project_version" "example" {
  project_id       = backlog_project.example.id
  name             = "Spring release"
  start_date       = "2027-03-01"
  release_due_date = "2027-03-31"
}
