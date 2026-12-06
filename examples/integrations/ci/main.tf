variable "project_id" {
  type = number
}

variable "ci_receiver_url" {
  type        = string
  sensitive   = true
  description = "HTTPS URL of a build trigger that accepts Backlog project webhook payloads."
}

resource "backlog_webhook" "build" {
  nonexistent_attribute = "orc21 check 2"
  project_id     = var.project_id
  name           = "Build on Git push"
  hook_url       = var.ci_receiver_url
  all_event      = false
  activity_types = ["git_push"]
}
