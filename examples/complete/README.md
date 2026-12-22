# Complete Backlog project

This example creates the `EXAMPLE` project, adds Alice and Bob as direct members,
grants Alice project administrator privileges, and attaches the Engineering team.
It also creates an Incident issue type, an In review status, an Operations category,
a Spring release version, and a webhook for issue creation and updates.

## Configure a test space

Choose an unused project key in [main.tf](main.tf). Replace these dummy values
with the final space URL, a Backlog administrator API key, and a receiver you control.

```sh
export TF_VAR_backlog_base_url="https://example.backlog.com"
export TF_VAR_backlog_api_key="dummy-api-key"
export TF_VAR_webhook_url="https://hooks.example.com/backlog"
```

Keep real credentials out of version control. Protect the state file because
it contains the webhook URL.

Set the following inputs in a local `terraform.tfvars` file if your space
uses different names. The login IDs and team must already exist. A value of
`true` grants administrator privileges after the user joins the project.

```hcl
members = {
  alice = true
  bob   = false
}

team_name                = "Engineering"
fallback_issue_type_name = "Task"
```

## Workflow and deletion

The example looks up exactly one default issue type named `Task` in the new
project. Backlog moves Incident issues to that type if you delete Incident.

The [status order](../../docs/resources/project_status_order.md) assumes four
built-in statuses and inserts In review between In Progress and Resolved.
Include every status ID exactly once if you extend the workflow. Deleting
In review moves its issues to In Progress.

Destroying the entire example deletes the project. Use a disposable project.
