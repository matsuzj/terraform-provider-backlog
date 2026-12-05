variable "project_id" {
  type = number
}

variable "relay_url" {
  type        = string
  sensitive   = true
  description = "Public HTTPS URL of the Slack relay, including its secret path."
}

resource "backlog_webhook" "slack" {
  project_id     = var.project_id
  name           = "Issue notifications for Slack"
  hook_url       = var.relay_url
  all_event      = false
  activity_types = ["issue_created", "issue_updated", "issue_commented"]
}
