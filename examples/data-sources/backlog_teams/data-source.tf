data "backlog_teams" "example" {}

output "teams" {
  value = data.backlog_teams.example.items
}
