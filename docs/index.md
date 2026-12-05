# Backlog Provider

Use the Backlog provider to manage project settings in [Nulab Backlog](https://backlog.com/). Terraform can configure project features, memberships, issue types, statuses, categories, versions, custom fields, and webhooks. Data sources can look up existing projects, settings, and Git repositories.

## Example Usage

```hcl
terraform {
  required_providers {
    backlog = {
      source = "matsuzj/backlog"
    }
  }
}

provider "backlog" {}

resource "backlog_project" "example" {
  project_key = "EXAMPLE"
  name        = "Example Project"
}
```

Set `BACKLOG_BASE_URL` and `BACKLOG_API_KEY` in the environment before running Terraform with this example. Creating or deleting a project requires a Backlog space administrator. Project administrators can update their projects.

## Argument Reference

- `base_url` (String, Optional) The final HTTPS URL of the Backlog space, such as `https://example.backlog.com`. When omitted, the provider reads `BACKLOG_BASE_URL`. The provider stops at redirects.
- `api_key` (String, Optional, Sensitive) The Backlog API key. When omitted, the provider reads `BACKLOG_API_KEY`. The provider sends it in the `Backlog-API-Key` request header.
