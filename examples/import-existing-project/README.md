# Import an existing Backlog project

Use Terraform 1.5 or later to bring existing objects into state. This example
mirrors [complete](../complete/) and adds a Platform custom field. All IDs
and settings are placeholders. Work in a copy and check that another state
doesn't already manage these objects.

## Match the existing project

1. Find the numeric project ID by key with [backlog_projects](../../docs/data-sources/projects.md).
   Use the [project collections](../../docs/guides/project_collections.md) to
   identify each existing object.
2. Edit [imports.tf](imports.tf). The project and status order use the project
   ID alone (`7`). Other resources use `project_id/object_id`. A direct
   membership and its administrator grant both use the numeric user ID
   (`7/42` for Alice). Team-inherited access has no direct membership to import.
3. Match [main.tf](main.tf) to the current settings, including user and team
   IDs. Keep the member and administrator keys consistent with the import
   addresses. Remove unused imports and their corresponding resource instances
   together. Include every status exactly once in its current order.
4. Choose valid replacement IDs for the issue type and custom status. These
   identify where issues move on deletion. They must differ from the objects
   being imported. Terraform may need to record these settings in state.

## Review the import

Supply the space URL, administrator API key and existing webhook URL securely.
Keep credentials out of version control and protect state and saved plans.

```sh
export TF_VAR_backlog_base_url="https://example.backlog.com"
export TF_VAR_backlog_api_key="dummy-api-key"
export TF_VAR_webhook_url="https://hooks.example.com/backlog"

terraform init
terraform plan -out=import.tfplan
```

Check each import address and ID. Resolve unexpected updates, creates,
replacements or deletions before proceeding. Applying a plan can change
Backlog settings in the same operation as the import.

```sh
terraform apply import.tfplan
terraform plan
```

Confirm the follow-up plan shows no changes. You can keep the import blocks
as a record. Keep the resource declarations in place. Destroying this
configuration can delete the existing project.
