resource "backlog_project" "example" {
  project_key          = "EXAMPLE"
  name                 = "Example Project"
  chart_enabled        = true
  subtasking_enabled   = true
  text_formatting_rule = "markdown"
}
