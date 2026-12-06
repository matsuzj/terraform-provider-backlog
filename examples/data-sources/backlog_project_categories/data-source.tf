data "backlog_project_categories" "example" {
  project_id = 7
}

output "categories" {
  value = data.backlog_project_categories.example.items
}
