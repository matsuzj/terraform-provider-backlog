---
page_title: "Project management"
---

# Project management

The project resource manages project identity, feature switches, formatting and archiving. Project-scoped resources manage direct membership, administrator grants, team assignments, issue types and templates, custom statuses and their order, categories, versions, custom fields and webhooks. The [API mapping](api-mapping.md) lists the operations for each resource.

See the [complete project example](../../examples/complete/) for a new project. For an existing project, follow the [import guide](importing-existing-project.md) and [import example](../../examples/import-existing-project/).

## Give a member administrator privileges

The following configuration adds user 42 to project 7 and grants that user the project administrator role. The references tell Terraform to create the membership before the grant and revoke the grant first when destroying both. If the direct membership or grant already exists, import the corresponding resource before applying.

```hcl
resource "backlog_project_administrator" "lead" {
  project_id = backlog_project_user.lead.project_id
  user_id    = backlog_project_user.lead.user_id
}

resource "backlog_project_user" "lead" {
  project_id = 7
  user_id    = 42
}
```

To revoke only the grant, remove the administrator resource and keep the user resource. [Direct membership](../resources/project_user.md) · [Administrator grants](../resources/project_administrator.md)

## Add a review status between In Progress and Resolved

This example assumes the project starts with the four built-in statuses. Check the existing statuses first and include every additional status in the desired order. Backlog requires Open first, Closed last and In Progress before Resolved.

```hcl
resource "backlog_project_status" "review" {
  project_id           = 7
  name                 = "In review"
  color                = "#868cb7"
  substitute_status_id = 2
}

# This project has four built-in statuses and one custom review status.
resource "backlog_project_status_order" "workflow" {
  project_id = backlog_project_status.review.project_id
  status_ids = [1, 2, backlog_project_status.review.id, 3, 4]
}
```

The reference to `review.id` lets Terraform create the status before submitting the order. Deleting the order resource preserves the current order. Deleting the review status moves its issues to status 2. [Custom statuses](../resources/project_status.md) · [Status order](../resources/project_status_order.md)

## Finding IDs

Look up the [project ID](../data-sources/projects.md), then list the [project settings](project_collections.md) to match each object by name. For repository IDs, clone URLs and Git webhook configuration status, use the [Git repository lookups](../data-sources/git_repository.md).

## API coverage notes

The project update API exposes feature switches for Git, Wiki, documents and file sharing. Project icon, disk usage, recent updates, individual issues, Wiki content, repository contents and individual select-list custom field items are listed with reasons under [Outside the provider's scope](api-mapping.md#outside-the-providers-scope). [Project update API](https://developer.nulab.com/ja/docs/backlog/api/2/update-project/) · [Backlog API index](https://developer.nulab.com/ja/docs/backlog/)
