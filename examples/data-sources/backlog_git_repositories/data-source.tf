data "backlog_git_repositories" "project" {
  project_id = 7
}

output "repositories_without_git_webhooks" {
  value = [for repo in data.backlog_git_repositories.project.repositories : repo.name if !repo.hook_configured]
}
