data "backlog_user" "example" {
  user_id = "alice"
}

output "user_id" {
  value = data.backlog_user.example.id
}
