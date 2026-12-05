resource "backlog_project_status" "review" {
  project_id           = 7
  name                 = "In review"
  color                = "#868cb7"
  substitute_status_id = 2
}
