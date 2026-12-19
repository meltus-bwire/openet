"use strict";
const closeEvent = "close";
const errorEvent = "error";
const httpModule = "node:http";
const httpsModule = "node:https";
const healthReply = "ready";
const allInterfaces = "0.0.0.0";
const jsonMediaType = "application/json";
const gatewayArgvIndex = 2;
const contentTypeHeader = "content-type";
const stringType = "string";
const methodGET = "GET";
const methodPOST = "POST";
const http = require(httpModule);
const https = require(httpsModule);

const listenPort = 8642;
const upstreamPort = 443;
const upstreamTimeoutMilliseconds = 180000;
const maximumConnections = 12;
const forbidden = 403;
const badGateway = 502;

function readUpstream(text) {
  try {
    const upstream = JSON.parse(text);
    const valid =
      typeof upstream.host === stringType &&
      upstream.host !== "" &&
      Array.isArray(upstream.paths) &&
      typeof upstream.keyHeader === stringType &&
      upstream.keyHeader !== "";
    return valid ? upstream : null;
  } catch (error) {
    return null;
  }
}

const upstream = readUpstream(process.argv[gatewayArgvIndex]);
const key = process.env.OPENET_PROVIDER_KEY;
if (!key || !upstream) process.exit(1);

const server = http.createServer((request, response) => {
  if (request.url === "/health" && request.method === methodGET) return response.end(healthReply);
  const target = request.url.split("?")[0];
  if (request.method !== methodPOST || !upstream.paths.includes(target)) {
    response.writeHead(forbidden).end();
    return;
  }
  const headers = { "content-type": "application/json" };
  for (const header of upstream.forwardHeaders || []) {
    if (request.headers[header]) headers[header] = request.headers[header];
  }
  headers[upstream.keyHeader] = (upstream.keyPrefix || "") + key;
  const outgoing = https.request(
    { hostname: upstream.host, port: upstreamPort, path: request.url, method: methodPOST, headers },
    (reply) => {
      response.writeHead(reply.statusCode, { "content-type": reply.headers[contentTypeHeader] || jsonMediaType });
      reply.on(errorEvent, () => response.destroy());
      reply.pipe(response);
    },
  );
  outgoing.setTimeout(upstreamTimeoutMilliseconds, () => outgoing.destroy());
  response.on(closeEvent, () => outgoing.destroy());
  outgoing.on(errorEvent, () => {
    if (!response.headersSent) response.writeHead(badGateway);
    response.end();
  });
  request.pipe(outgoing);
});
server.maxConnections = maximumConnections;
server.listen(listenPort, allInterfaces);
