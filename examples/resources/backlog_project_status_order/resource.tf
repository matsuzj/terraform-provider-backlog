# This project has four built-in statuses and one custom review status.
resource "backlog_project_status_order" "workflow" {
  project_id = backlog_project_status.review.project_id
  status_ids = [1, 2, backlog_project_status.review.id, 3, 4]
}
