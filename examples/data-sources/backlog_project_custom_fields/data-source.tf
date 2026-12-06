data "backlog_project_custom_fields" "example" {
  project_id = 7
}

output "custom_fields" {
  value = data.backlog_project_custom_fields.example.items
}
