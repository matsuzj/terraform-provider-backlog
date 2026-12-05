resource "backlog_project_administrator" "lead" {
  project_id = backlog_project_user.lead.project_id
  user_id    = backlog_project_user.lead.user_id
}

resource "backlog_project_user" "lead" {
  project_id = 7
  user_id    = 42
}
