resource "backlog_custom_field" "example" {
  project_id = backlog_project.example.id
  name       = "Platform"
  type_id    = 5
  items      = ["Desktop", "Mobile"]
}
