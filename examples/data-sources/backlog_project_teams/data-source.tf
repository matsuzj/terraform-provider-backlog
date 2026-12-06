data "backlog_project_teams" "example" {
  project_id = 7
}

output "teams" {
  value = data.backlog_project_teams.example.items
}
