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

resource "backlog_project" "example" {
  project_key          = "EXAMPLE"
  name                 = "Example Project"
  chart_enabled        = true
  subtasking_enabled   = true
  use_dev_attributes   = true
  text_formatting_rule = "markdown"
}

data "backlog_user" "member" {
  for_each = var.members

  user_id = each.key
}

resource "backlog_project_user" "member" {
  for_each = data.backlog_user.member

  project_id = backlog_project.example.id
  user_id    = each.value.id
}

resource "backlog_project_administrator" "admin" {
  for_each = { for login, admin in var.members : login => admin if admin }

  project_id = backlog_project_user.member[each.key].project_id
  user_id    = backlog_project_user.member[each.key].user_id
}

data "backlog_team" "engineering" {
  name = var.team_name
}

resource "backlog_project_team" "engineering" {
  project_id = backlog_project.example.id
  team_id    = data.backlog_team.engineering.id
}

data "backlog_project_issue_types" "existing" {
  project_id = backlog_project.example.id
}

resource "backlog_issue_type" "incident" {
  project_id       = backlog_project.example.id
  name             = "Incident"
  color            = "#990000"
  template_summary = "[Incident] "

  substitute_issue_type_id = one([
    for item in data.backlog_project_issue_types.existing.items : item.id
    if item.name == var.fallback_issue_type_name
  ])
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
