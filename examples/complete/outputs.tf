output "project_id" {
  value = backlog_project.example.id
}

output "member_ids" {
  value = { for login, member in backlog_project_user.member : login => member.user_id }
}

output "administrator_ids" {
  value = { for login, admin in backlog_project_administrator.admin : login => admin.user_id }
}

output "team_id" {
  value = backlog_project_team.engineering.team_id
}

output "issue_type_id" {
  value = backlog_issue_type.incident.id
}

output "status_ids" {
  value = backlog_project_status_order.workflow.status_ids
}

output "category_id" {
  value = backlog_project_category.example.id
}

output "version_id" {
  value = backlog_project_version.example.id
}

output "webhook_id" {
  value = backlog_webhook.issues.id
}
