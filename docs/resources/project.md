# backlog_project

Manages project identity, features and archive status. Creating or deleting a project requires a space administrator. Project administrators can update project settings. [Backlog project API](https://developer.nulab.com/ja/docs/backlog/api/2/update-project/)

## Example

```hcl
resource "backlog_project" "example" {
  project_key          = "EXAMPLE"
  name                 = "Example Project"
  chart_enabled        = true
  subtasking_enabled   = true
  text_formatting_rule = "markdown"
}
```

## Attributes

| Attribute | Type | Configuration |
|---|---|---|
| `project_key` | string | Required. Uppercase letters, digits and underscores. |
| `name` | string | Required. Project name. |
| `chart_enabled` | boolean | Optional. Enable charts. |
| `use_resolved_for_chart` | boolean | Optional. Treat Resolved and later statuses as Closed in charts. |
| `subtasking_enabled` | boolean | Optional. Enable parent-child issues. |
| `grandchild_issue_enabled` | boolean | Optional. Enable third-level subtasks. Effective only when subtasking_enabled is true. |
| `project_leader_can_edit_project_leader` | boolean | Optional. Allow project administrators to manage each other. |
| `use_wiki` | boolean | Optional. Enable Wiki. |
| `use_document` | boolean | Optional. Enable Documents. |
| `use_file_sharing` | boolean | Optional. Enable shared files. |
| `use_wiki_tree_view` | boolean | Optional. Enable Wiki tree view. |
| `use_subversion` | boolean | Optional. Enable Subversion. |
| `use_git` | boolean | Optional. Enable Git. |
| `use_original_image_size_at_wiki` | boolean | Optional. Display Wiki images at their original size. |
| `archived` | boolean | Optional. Whether the project is archived. Backlog applies this after creation. |
| `use_dev_attributes` | boolean | Optional. Enable priorities, versions, and milestones. |
| `text_formatting_rule` | string | Optional. `backlog` or `markdown`. |
| `id` | integer | Read-only. Numeric project ID. |
| `display_order` | integer | Read-only. Display order assigned by Backlog. |

Omitted optional settings take their values from Backlog.

## Import

Find the project by key in [`backlog_projects`](../data-sources/projects.md). Declare the matching resource and import its numeric ID.

```sh
terraform import backlog_project.example 12345
terraform plan
```

Compare the planned name, key and feature switches with the settings you intend to manage.

## Changes and deletion

Updating the project key keeps the same numeric ID. To archive at creation, the provider creates the project and then updates its archive flag. Destroy deletes the project. Set `archived = true` to keep an archived project.
