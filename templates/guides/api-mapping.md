---
page_title: "Backlog API mapping"
---

# Backlog API mapping

| Terraform operation | Backlog API | Request format | Notes |
|---|---|---|---|
| Project create | `POST /api/v2/projects` | form encoded | Administrator; `archived` is not accepted |
| Project read | `GET /api/v2/projects/:projectIdOrKey` | path | Numeric ID is used by managed resources |
| Project update | `PATCH /api/v2/projects/:projectIdOrKey` | form encoded | Project key is officially updateable |
| Project delete | `DELETE /api/v2/projects/:projectIdOrKey` | path | Administrator |
| Project data source | `GET /api/v2/projects/:projectIdOrKey` | path | Select by ID or key |
| Projects list | `GET /api/v2/projects` | query | Optional `archived` and `all` filters |
| `backlog_users` data source | `GET /api/v2/users` | none | Administrator or project administrator; no paging; keeps `id`, `userId`, `name` |
| `backlog_teams` data source | `GET /api/v2/teams` | query | Administrator or project administrator; `count=100` and `offset` until a page has fewer than 100 teams; keeps `id`, `name` |
| `backlog_user` data source | `GET /api/v2/users` | none | Administrator or project administrator; provider filters the list by `id` or `userId`; keeps `id`, `userId`, `name` |
| `backlog_team` data source | `GET /api/v2/teams` | query | Administrator or project administrator; provider filters the paginated list by `id` or `name`; keeps `id`, `name` |

## Attribute mapping

| Terraform | Backlog request/response | Behavior |
|---|---|---|
| `id` | `id` | Computed stable numeric identity |
| `project_key` | `key` / `projectKey` | Required resource input; mutable in place |
| `name` | `name` | Required resource input |
| `chart_enabled` | `chartEnabled` | Optional + Computed |
| `use_resolved_for_chart` | `useResolvedForChart` | Optional + Computed |
| `subtasking_enabled` | `subtaskingEnabled` | Optional + Computed |
| `grandchild_issue_enabled` | `grandchildIssueEnabled` | Optional + Computed |
| `project_leader_can_edit_project_leader` | `projectLeaderCanEditProjectLeader` | Optional + Computed |
| `use_wiki` | `useWiki` | Optional + Computed |
| `use_document` | `useDocument` | Optional + Computed |
| `use_file_sharing` | `useFileSharing` | Optional + Computed |
| `use_wiki_tree_view` | `useWikiTreeView` | Optional + Computed |
| `use_subversion` | `useSubversion` | Optional + Computed |
| `use_git` | `useGit` | Optional + Computed |
| `use_original_image_size_at_wiki` | `useOriginalImageSizeAtWiki` | Optional + Computed |
| `text_formatting_rule` | `textFormattingRule` | Optional + Computed; `backlog` or `markdown` |
| `archived` | `archived` | Optional + Computed; update-only API field |
| `display_order` | `displayOrder` | Computed; no project API setter |
| `use_dev_attributes` | `useDevAttributes` | Optional + Computed |

`description` is deliberately omitted: it is not an Add/Get/Update Project field in the official API.

## Project-scoped API mapping

All paths below are relative to `/api/v2/projects/{project_id}`.

| Resource | Collection | Refresh | Mutations |
|---|---|---|---|
| `backlog_project_administrator` | `administrators` | List and match user ID | POST/DELETE collection with `userId` |
| `backlog_project_team` | `teams` | List and match team ID | POST/DELETE collection with `teamId` |
| `backlog_project_status` | `statuses` | List and match status ID | POST collection, PATCH item, DELETE item with `substituteStatusId` |
| `backlog_project_status_order` | `statuses` | List sorted by displayOrder | PATCH `statuses/updateDisplayOrder` with all `statusId[]` |
| `backlog_project_category` | `categories` | List and match numeric ID | POST collection, PATCH/DELETE item |
| `backlog_project_version` | `versions` | List and match numeric ID | POST collection, PATCH/DELETE item |
| `backlog_project_user` | `users` | List with `excludeGroupMembers=true` and match numeric user ID | POST/DELETE collection with `userId` |
| `backlog_custom_field` | `customFields` | List and match numeric ID | POST collection, PATCH/DELETE item |
| `backlog_issue_type` | `issueTypes` | List and match numeric ID | POST collection, PATCH item, DELETE item with `substituteIssueTypeId` |
| `backlog_webhook` | `webhooks` | GET item by numeric ID | POST collection, PATCH/DELETE item |

The [project collection data sources](project_collections.md) use GET on the corresponding collection paths above and return names and IDs. The direct user lookup passes `excludeGroupMembers=true`.

The [Git data sources](../data-sources/git_repository.md) use GET on `git/repositories` for the list and `git/repositories/{repoIdOrName}` for one repository, relative to the project path above.

See the [project management guide](project-management.md) for lookup data sources and the API coverage review.

## Not implemented

- OAuth 2.0

## Outside the provider's scope

- Managing individual Backlog issues (`backlog_issue`): issue management, not a project setting
- Project icon (`GET /api/v2/projects/:projectIdOrKey/image`, all roles): returns image content, not a project setting
- Project disk usage (`GET /api/v2/projects/:projectIdOrKey/diskUsage`, Administrator): a usage report, not a project setting
- Project recent updates (`GET /api/v2/projects/:projectIdOrKey/activities`, all roles): an activity report, not a project setting
- Wiki content and repository contents: project content, not project settings; the provider manages only the feature switches such as `use_wiki` and `use_git`, and repository lookups are covered by the Git data sources
- Individual select-list custom field items: declared through `items` on `backlog_custom_field`, so there is no separate resource
- Space information (`GET /api/v2/space`, all roles): returns only the space's own settings such as `spaceKey`, `name`, `lang`, `timezone`, and `textFormattingRule`, which no resource in this provider takes as input; the space URL is set with the provider's `base_url`
