// A Fetch handler for a Cloudflare Worker. Configure both secrets on the Worker.
const events = new Map([[1, "Issue created"], [2, "Issue updated"], [3, "Issue commented"]]);

export default {
  async fetch(request, env) {
    if (!env.RELAY_TOKEN || !env.SLACK_WEBHOOK_URL) {
      return new Response("Missing relay configuration", { status: 500 });
    }
    if (new URL(request.url).pathname !== `/backlog/${env.RELAY_TOKEN}`) {
      return new Response(null, { status: 404 });
    }
    if (request.method !== "POST") {
      return new Response(null, { status: 405, headers: { Allow: "POST" } });
    }
    let event;
    try {
      event = await request.json();
    } catch {
      return new Response("Expected JSON", { status: 400 });
    }
    const label = events.get(event?.type);
    if (!label) return new Response(null, { status: 204 });

    const key = event.project?.projectKey;
    const issue = event.content?.key_id;
    if (typeof key !== "string" || !Number.isSafeInteger(issue)) {
      return new Response("Missing issue identifier", { status: 400 });
    }
    const summary = typeof event.content.summary === "string" ? event.content.summary : "";
    const message = `${label}: ${key}-${issue}\n${summary}`.slice(0, 2900);
    const payload = {
      text: label,
      blocks: [{ type: "section", text: { type: "plain_text", text: message } }],
    };
    const result = await fetch(env.SLACK_WEBHOOK_URL, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(payload),
    });
    return new Response(null, { status: result.ok ? 204 : 502 });
  },
};
