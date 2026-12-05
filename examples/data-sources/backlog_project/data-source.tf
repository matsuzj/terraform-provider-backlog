data "backlog_project" "example" {
  project_key = "EXAMPLE"
}

output "project_id" {
  value = data.backlog_project.example.id
}
