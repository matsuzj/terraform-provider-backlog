data "backlog_users" "example" {}

output "users" {
  value = data.backlog_users.example.items
}
