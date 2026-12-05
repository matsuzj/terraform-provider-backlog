terraform {
  required_providers {
    backlog = {
      source = "matsuzj/backlog"
    }
  }
}

provider "backlog" {
  base_url = var.backlog_base_url
  api_key  = var.backlog_api_key
}

variable "backlog_base_url" {
  type = string
}

variable "backlog_api_key" {
  type      = string
  sensitive = true
}
