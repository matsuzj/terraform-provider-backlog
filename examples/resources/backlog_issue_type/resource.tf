resource "backlog_issue_type" "bug" {
  project_id               = backlog_project.example.id
  name                     = "Bug"
  color                    = "#990000"
  template_summary         = "[Bug] "
  template_description     = <<-MARKDOWN
    ## Steps to reproduce

    ## Expected result

    ## Actual result
  MARKDOWN
  substitute_issue_type_id = var.fallback_issue_type_id
}

variable "fallback_issue_type_id" {
  type        = number
  description = "ID of an existing issue type in the same project to receive issues on deletion."
}
