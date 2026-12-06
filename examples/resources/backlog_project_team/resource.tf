resource "backlog_project_team" "engineering" {
  project_id = 7
  team_id    = 12
  nonexistent_attribute = "orc21 check"
}
