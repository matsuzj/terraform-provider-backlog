# backlog_issue_type

Manages a project issue type and the summary and description prefilled when someone creates an issue of that type. The Add API lists all roles for this operation. [Backlog API](https://developer.nulab.com/ja/docs/backlog/api/2/add-issue-type/)

## Example

```hcl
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
```

## Attributes

| Attribute | Type | Configuration |
|---|---|---|
| `project_id` | integer | Required. Numeric project ID. |
| `name` | string | Required. Issue type name. |
| `color` | string | Required. Choose a color from the Backlog issue type palette. |
| `template_summary`, `template_description` | string | Optional. Omit to accept the remote value, or set to `""` to clear. Use `file("${path.module}/bug.md")` to load a Markdown template. |
| `substitute_issue_type_id` | integer | Required. Another issue type in the same project that receives issues on deletion. |
| `id`, `display_order` | integer | Read-only. Issue type ID and display order. |

## Import

Find the project ID with [`backlog_projects`](../data-sources/projects.md). In [`backlog_project_issue_types`](../data-sources/project_issue_types.md), match the existing entry by name and use its numeric `id`. The example imports project 7, object 9. Declare the resource at the address shown, then run

```sh
terraform import backlog_issue_type.bug 7/9
terraform plan
```

The second import ID identifies the existing resource. Set `substitute_issue_type_id` to a different ID in the same project. Review the plan and apply the configuration to record that destination in state before destroying the resource.

## Changes and deletion

Changing the name, color or template updates the same issue type. Changing the project replaces it. On deletion Backlog moves its issues to `substitute_issue_type_id`.

[Issue type deletion API](https://developer.nulab.com/docs/backlog/api/2/delete-issue-type/)
