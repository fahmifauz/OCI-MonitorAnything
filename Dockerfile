# syntax=docker/dockerfile:1

# Stage 1: Build React SPA Frontend
FROM node:22-alpine AS frontend-builder
WORKDIR /src/frontend
COPY frontend/package*.json ./
RUN npm ci --no-audit --no-fund
COPY frontend/ ./
RUN npm run build

# Stage 2: Build Single-Binary Hub (embedded UI + CGO SQLite) & Static Agent
FROM golang:1.27-bookworm AS go-builder
ARG VERSION=1.0.0
ENV GOTOOLCHAIN=auto
RUN apt-get update && apt-get install -y --no-install-recommends gcc libc6-dev && rm -rf /var/lib/apt/lists/*
WORKDIR /src/backend
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
COPY --from=frontend-builder /src/frontend/dist/ ./internal/webui/dist/
RUN CGO_ENABLED=1 go build -ldflags="-s -w -X main.version=${VERSION}" -o /out/oci-noc-hub ./cmd/hub
RUN CGO_ENABLED=0 go build -ldflags="-s -w -X main.version=${VERSION}" -o /out/oci-noc-agent ./cmd/agent

# Stage 3: Minimal Production Runtime Image (supports both Hub & Agent entrypoints)
FROM debian:bookworm-slim
ARG VERSION=1.0.0
LABEL org.opencontainers.image.title="OCI-MonitorAnything" \
      org.opencontainers.image.description="Self-hosted control plane, Always Free cost guard, and Telegram bot for Oracle Cloud Infrastructure (OCI)" \
      org.opencontainers.image.url="https://github.com/whxxyu/OCI-MonitorAnything" \
      org.opencontainers.image.source="https://github.com/whxxyu/OCI-MonitorAnything" \
      org.opencontainers.image.licenses="MIT" \
      org.opencontainers.image.version="${VERSION}"
RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates tzdata iproute2 \
    && rm -rf /var/lib/apt/lists/*
COPY --from=go-builder /out/oci-noc-hub /usr/local/bin/oci-noc-hub
COPY --from=go-builder /out/oci-noc-agent /usr/local/bin/oci-noc-agent
RUN groupadd --gid 10001 oci-noc \
    && useradd --uid 10001 --gid 10001 --no-create-home --shell /usr/sbin/nologin oci-noc \
    && mkdir -p /var/lib/oci-monitor-anything \
    && chown 10001:10001 /var/lib/oci-monitor-anything
WORKDIR /var/lib/oci-monitor-anything
# Hub (default entrypoint) runs unprivileged. The agent compose service
# overrides user to root because it needs host pid/net telemetry + IMDS.
USER 10001:10001
EXPOSE 9105
VOLUME ["/var/lib/oci-monitor-anything"]
ENTRYPOINT ["/usr/local/bin/oci-noc-hub"]
