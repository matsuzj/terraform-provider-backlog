data "backlog_git_repository" "app" {
  project_id = 7
  name       = "app"
}

output "clone_url" {
  value = data.backlog_git_repository.app.ssh_url
}
