# backlog_webhook

A project webhook belongs to the project identified by `project_id`. Changing the project replaces the resource. A space or project administrator can create a webhook. [Backlog API](https://developer.nulab.com/ja/docs/backlog/api/2/add-webhook/)

## Example

```hcl
resource "backlog_webhook" "example" {
  project_id        = backlog_project.example.id
  name              = "Build notifications"
  hook_url          = var.webhook_url
  all_event         = false
  activity_type_ids = [1, 2]
}

variable "webhook_url" {
  type      = string
  sensitive = true
}
```

## Attributes

| Attribute | Type | Configuration |
|---|---|---|
| project_id | integer | Required |
| id | integer | Computed |
| name | string | Required |
| hook_url | string | Required |
| description | string | Optional, defaults from Backlog |
| all_event | boolean | Optional, defaults from Backlog |
| activity_types | set of strings | Optional event names from the table below |
| activity_type_ids | set of integers | Optional, defaults from Backlog |

hook_url is sensitive and is stored in Terraform state. Protect the state backend. Use `all_event` for every event. For selected events, configure either `activity_types` or `activity_type_ids`.

Set `activity_type_ids` to `[]` to request clearing the collection. Omit the attribute to accept the value supplied by Backlog.

## Import

Find the project ID with [`backlog_projects`](../data-sources/projects.md). In [`backlog_project_webhooks`](../data-sources/project_webhooks.md), match the existing entry by name and use its numeric `id`. The example imports project 7, object 9. Declare the resource at the address shown, then run

```sh
terraform import backlog_webhook.example 7/9
terraform plan
```

Review the plan against the existing Backlog settings before applying changes.

## Changes and deletion

Changing the URL or event selection updates the existing subscription. Changing the project replaces it. Destroy removes this subscription and stops future delivery through it. See the [Slack and CI examples](https://github.com/matsuzj/terraform-provider-backlog/blob/main/examples/integrations/README.md).

## Named events

Set `all_event = false` and, for example, `activity_types = ["git_push", "pull_request_created"]`. Use an empty set to clear the selection. Refresh and import return both representations when all IDs have known names. For an unrecognized ID, the full numeric set remains available and the names attribute is null.

| ID | Event | ID | Event |
|---:|---|---:|---|
| 1 | `issue_created` | 23 | `milestone_updated` |
| 2 | `issue_updated` | 24 | `milestone_deleted` |
| 3 | `issue_commented` | 25 | `project_group_added` |
| 4 | `issue_deleted` | 26 | `project_group_removed` |
| 5 | `wiki_created` | 34 | `status_deleted` |
| 6 | `wiki_updated` | 35 | `issue_dates_bulk_updated` |
| 7 | `wiki_deleted` | 36 | `document_created` |
| 8 | `shared_file_created` | 37 | `document_deleted` |
| 9 | `shared_file_updated` | 38 | `document_title_updated` |
| 10 | `shared_file_deleted` | 39 | `document_updated` |
| 11 | `subversion_commit` | 40 | `document_commented` |
| 12 | `git_push` | 41 | `document_comment_updated` |
| 13 | `git_repository_created` | 42 | `document_comment_deleted` |
| 14 | `issues_bulk_updated` | 43 | `document_comment_replied` |
| 15 | `project_user_added` | 44 | `document_comment_reply_updated` |
| 16 | `project_user_removed` | 45 | `document_comment_reply_deleted` |
| 17 | `comment_notification_added` | 46 | `document_attachment_added` |
| 18 | `pull_request_created` | 47 | `issues_bulk_created` |
| 19 | `pull_request_updated` | 48 | `documents_bulk_created` |
| 20 | `pull_request_commented` | 49 | `document_mentioned` |
| 21 | `pull_request_deleted` | 50 | `related_issue_added` |
| 22 | `milestone_created` | 51 | `related_issue_deleted` |

[Backlog activity types](https://developer.nulab.com/ja/docs/backlog/api/2/get-recent-updates/)
