variable "backlog_base_url" {
  type = string
}

variable "backlog_api_key" {
  type      = string
  sensitive = true
}

variable "webhook_url" {
  type        = string
  description = "HTTPS endpoint for issue notifications."
  sensitive   = true
}
