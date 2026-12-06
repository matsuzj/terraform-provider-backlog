data "backlog_project_webhooks" "example" {
  project_id = 7
}

output "webhooks" {
  value = data.backlog_project_webhooks.example.items
}
