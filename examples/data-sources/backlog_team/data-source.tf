data "backlog_team" "example" {
  name = "Engineering"
}

output "team_id" {
  value = data.backlog_team.example.id
}
