// Private, single-job gateway. The agent has no public route. Only the
// gateway receives a real credential. Never redirect, tunnel, or relay a URL
// chosen by the guest. Do not log headers, bodies, keys or provider output.
"use strict";
const http = require("node:http");
const https = require("node:https");
const claude = process.argv[2] === "claude";
const hostname = claude ? "api.anthropic.com" : "api.openai.com";
const key = process.env.BITCREW_PROVIDER_KEY;
if (!key || !["codex", "claude"].includes(process.argv[2])) process.exit(1);
const server = http.createServer((req, res) => {
  if (req.url === "/health" && req.method === "GET") return res.end("ready");
  const target = req.url.split("?")[0];
  const allowed = claude
    ? ["/v1/messages", "/v1/messages/count_tokens"]
    : ["/v1/responses", "/v1/responses/compact", "/v1/chat/completions"];
  if (req.method !== "POST" || !allowed.includes(target)) {
    res.writeHead(403).end();
    return;
  }
  const headers = { "content-type": "application/json" };
  for (const h of ["accept", "anthropic-version", "anthropic-beta", "user-agent"]) {
    if (req.headers[h]) headers[h] = req.headers[h];
  }
  if (claude) headers["x-api-key"] = key;
  else headers.authorization = "Bearer " + key;
  const upstream = https.request({ hostname, port: 443, path: req.url, method: "POST", headers }, (reply) => {
    res.writeHead(reply.statusCode, { "content-type": reply.headers["content-type"] || "application/json" });
    reply.on("error", () => res.destroy());
    reply.pipe(res);
  });
  upstream.setTimeout(180000, () => upstream.destroy());
  res.on("close", () => upstream.destroy());
  upstream.on("error", () => {
    if (!res.headersSent) res.writeHead(502);
    res.end();
  });
  req.pipe(upstream);
});
server.maxConnections = 12;
server.listen(8642, "0.0.0.0");
