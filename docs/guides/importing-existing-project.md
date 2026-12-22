---
page_title: "Import an existing Backlog project"
---

# Import an existing Backlog project

Use Terraform 1.5 or later with the Backlog provider configured for the target space. Importing a project brings only the project itself into state. Add a separate import block for each setting or assignment you want Terraform to manage. Check that no other Terraform address or state already manages the same object.

## Find the numeric IDs

Look up the [project](../data-sources/project.md) by key, the [user](../data-sources/user.md) by login ID and the [team](../data-sources/team.md) by name. Replace the sample values with your own.

```hcl
data "backlog_project" "existing" {
  project_key = "EXAMPLE"
}

data "backlog_user" "alice" {
  user_id = "alice"
}

data "backlog_team" "engineering" {
  name = "Engineering"
}

output "import_ids" {
  value = {
    project = data.backlog_project.existing.id
    user    = data.backlog_user.alice.id
    team    = data.backlog_team.engineering.id
  }
}
```

Run `terraform init` and `terraform plan` to read the IDs from the proposed output. Use the [project collections guide](project_collections.md) to confirm existing assignments and find other objects by name within the project. A user who has access only through a team has no direct membership to import.

## Import IDs

Use positive integers for every ID. The project and its status order each use the project ID alone. For other resources, separate the two IDs with a slash.

| Resource | Import ID | Example |
|---|---|---|
| `backlog_project` | `project_id` | `7` |
| `backlog_project_user` | `project_id/user_id` | `7/42` |
| `backlog_project_administrator` | `project_id/user_id` | `7/42` |
| `backlog_project_team` | `project_id/team_id` | `7/12` |
| `backlog_issue_type` | `project_id/issue_type_id` | `7/9` |
| `backlog_project_status` | `project_id/status_id` | `7/101` |
| `backlog_project_status_order` | `project_id` | `7` |
| `backlog_project_category` | `project_id/category_id` | `7/13` |
| `backlog_project_version` | `project_id/version_id` | `7/14` |
| `backlog_webhook` | `project_id/webhook_id` | `7/15` |
| `backlog_custom_field` | `project_id/custom_field_id` | `7/16` |

Direct membership and an administrator grant are separate assignments. If Alice has both, use her numeric `id` for both imports, even though the lookup takes her login string as `user_id`.

## Write import blocks

For project 7 and direct member 42, add these blocks to `imports.tf`. Replace the IDs and match each `to` address to the intended resource instance.

```hcl
import {
  to = backlog_project.existing
  id = "7"
}

import {
  to = backlog_project_user.alice
  id = "7/42"
}
```

If you already have matching resource blocks, proceed to the review step. For missing resource blocks, ask Terraform to draft them in a new file. The output path must not already exist.

```sh
terraform plan -generate-config-out=generated.tf
```

Edit the draft to match the current Backlog settings. For example, set the membership's `project_id` to `backlog_project.existing.id` so Terraform tracks the dependency. Keep API keys and sensitive webhook URLs out of version control. Protect generated files, saved plans and state.

## Review and apply

- Import only custom statuses as `backlog_project_status`. For `backlog_project_status_order`, include every built-in and custom status exactly once in the current order.
- For issue types and custom statuses, set `substitute_issue_type_id` or `substitute_status_id` to a different existing ID of the same kind in the project. These settings tell Backlog where to move issues on deletion. Terraform may need to record them in state during import.

```sh
terraform plan -out=import.tfplan
```

Check each address and ID. **Applying the plan can change Backlog during import.** Resolve unexpected creates, updates, replacements or deletions and rerun the plan before applying it.

```sh
terraform apply import.tfplan
terraform plan
```

Confirm the follow-up plan shows no changes. You can keep the import blocks as a record. Keep the resource blocks in place while Terraform manages the objects. Removing the project resource block and applying the resulting destroy plan can delete the existing project.
