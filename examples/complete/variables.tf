variable "backlog_base_url" {
  type = string
}

variable "backlog_api_key" {
  type      = string
  sensitive = true
}

variable "members" {
  type        = map(bool)
  description = "Map of existing login IDs to whether each member should be a project administrator."
  default = {
    alice = true
    bob   = false
  }
}

variable "team_name" {
  type    = string
  default = "Engineering"
}

variable "fallback_issue_type_name" {
  type        = string
  description = "Default issue type that receives issues when Incident is deleted."
  default     = "Task"
}

variable "webhook_url" {
  type        = string
  description = "HTTPS endpoint for issue notifications."
  sensitive   = true
}
