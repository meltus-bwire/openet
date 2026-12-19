FROM node:22-bookworm-slim
COPY --chmod=0555 gateway.cjs /opt/bitcrew/gateway.cjs
WORKDIR /project
ARG CODEX_VERSION=0.178.0
ARG CLAUDE_VERSION=2.1.351
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates git ripgrep \
    && rm -rf /var/lib/apt/lists/* \
    && npm install --global --no-audit --no-fund @openai/codex@${CODEX_VERSION} @anthropic-ai/claude-code@${CLAUDE_VERSION} \
    && npm cache clean --force && codex --version && claude --version
USER node
