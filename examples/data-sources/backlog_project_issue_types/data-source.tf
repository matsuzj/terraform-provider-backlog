data "backlog_project_issue_types" "existing" {
  project_id = 7
}

output "issue_types" {
  value = data.backlog_project_issue_types.existing.items
}
