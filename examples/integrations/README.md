# Backlog project webhook examples

Each directory contains Terraform configuration for one project webhook. Use your existing Backlog provider configuration and a project administrator credential.

## Slack issue notifications

Deploy [the relay](slack/relay.mjs) as a Cloudflare Worker module with a public HTTPS endpoint. Set two Worker secrets: `SLACK_WEBHOOK_URL` is the incoming webhook for the destination channel, and `RELAY_TOKEN` is a long random URL-safe secret. Pass the Worker's URL including `/backlog/<RELAY_TOKEN>` as `relay_url` in the [Slack Terraform example](slack/main.tf). Keep the state backend private because it contains this receiver URL.

The relay accepts issue creation, update and comment events and posts the issue key and summary as plain text. Use the test delivery in the Backlog project webhook settings to verify the connection. The Slack credential is stored on the Worker. [Slack incoming webhooks](https://docs.slack.dev/messaging/sending-messages-using-incoming-webhooks/) · [Backlog webhook test delivery](https://support-ja.backlog.com/hc/ja/articles/360036147713)

## CI builds

Set `project_id` and `ci_receiver_url` in the [CI Terraform example](ci/main.tf). The receiver must accept Backlog JSON over HTTPS and start a build on a Git push event. This webhook covers all repositories in the project. For a repository-specific build, filter for the intended repository in the receiver before triggering the job. CI systems that require their own trigger payload or authentication header need an adapter at the receiver URL.
