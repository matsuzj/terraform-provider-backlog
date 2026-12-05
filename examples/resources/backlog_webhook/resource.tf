resource "backlog_webhook" "example" {
  project_id        = backlog_project.example.id
  name              = "Build notifications"
  hook_url          = var.webhook_url
  all_event         = false
  activity_type_ids = [1, 2]
}

variable "webhook_url" {
  type      = string
  sensitive = true
}
