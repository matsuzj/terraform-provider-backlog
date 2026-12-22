# Replace the sample IDs and match the settings in main.tf before planning.
import {
  to = backlog_project.example
  id = "7"
}

import {
  to = backlog_project_user.member["alice"]
  id = "7/42"
}

import {
  to = backlog_project_user.member["bob"]
  id = "7/43"
}

import {
  to = backlog_project_administrator.admin["alice"]
  id = "7/42"
}

import {
  to = backlog_project_team.engineering
  id = "7/12"
}

import {
  to = backlog_issue_type.incident
  id = "7/9"
}

import {
  to = backlog_project_status.review
  id = "7/101"
}

import {
  to = backlog_project_status_order.workflow
  id = "7"
}

import {
  to = backlog_project_category.example
  id = "7/13"
}

import {
  to = backlog_project_version.example
  id = "7/14"
}

import {
  to = backlog_webhook.issues
  id = "7/15"
}

import {
  to = backlog_custom_field.example
  id = "7/16"
}
