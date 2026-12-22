terraform {
  required_version = ">= 1.5.0"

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

resource "backlog_project" "example" {
  project_key          = "EXAMPLE"
  name                 = "Example Project"
  chart_enabled        = true
  subtasking_enabled   = true
  use_dev_attributes   = true
  text_formatting_rule = "markdown"
}

resource "backlog_project_user" "member" {
  for_each = {
    alice = 42
    bob   = 43
  }

  project_id = backlog_project.example.id
  user_id    = each.value
}

resource "backlog_project_administrator" "admin" {
  for_each = toset(["alice"])

  project_id = backlog_project_user.member[each.key].project_id
  user_id    = backlog_project_user.member[each.key].user_id
}

resource "backlog_project_team" "engineering" {
  project_id = backlog_project.example.id
  team_id    = 12
}

resource "backlog_issue_type" "incident" {
  project_id               = backlog_project.example.id
  name                     = "Incident"
  color                    = "#990000"
  template_summary         = "[Incident] "
  substitute_issue_type_id = 8
}

resource "backlog_project_status" "review" {
  project_id           = backlog_project.example.id
  name                 = "In review"
  color                = "#868cb7"
  substitute_status_id = 2
}

# This project has four built-in statuses and one custom review status.
resource "backlog_project_status_order" "workflow" {
  project_id = backlog_project_status.review.project_id
  status_ids = [1, 2, backlog_project_status.review.id, 3, 4]
}

resource "backlog_project_category" "example" {
  project_id = backlog_project.example.id
  name       = "Operations"
}

resource "backlog_project_version" "example" {
  project_id       = backlog_project.example.id
  name             = "Spring release"
  start_date       = "2027-03-01"
  release_due_date = "2027-03-31"
}

resource "backlog_webhook" "issues" {
  project_id     = backlog_project.example.id
  name           = "Issue notifications"
  hook_url       = var.webhook_url
  all_event      = false
  activity_types = ["issue_created", "issue_updated"]
}

resource "backlog_custom_field" "example" {
  project_id = backlog_project.example.id
  name       = "Platform"
  type_id    = 5
  items      = ["Desktop", "Mobile"]
}
