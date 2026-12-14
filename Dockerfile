# syntax=docker/dockerfile:1
#
# Self-contained 3-stage Docker build for ARTEX:
#   Stage 1 (web-builder): Next.js 16 static UI export (strictly NEXT_PUBLIC_MOCK=0)
#   Stage 2 (go-builder):  Go 1.26 single-binary build with embedded Web UI (-tags embedui)
#   Stage 3 (runtime):     Minimal Debian Bookworm control-plane runtime

FROM node:22-bookworm-slim AS web-builder
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY web/ ./
ENV NEXT_PUBLIC_MOCK=0 \
    NEXT_TELEMETRY_DISABLED=1
RUN npm run build:static

FROM golang:1.26-bookworm AS go-builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN rm -rf server/webui/dist && mkdir -p server/webui/dist
COPY --from=web-builder /src/web/out/ ./server/webui/dist/
RUN CGO_ENABLED=0 go build -tags embedui -ldflags="-s -w" -o /out/artex ./cmd/artex

FROM debian:bookworm-slim AS runtime
RUN apt-get update && apt-get install -y --no-install-recommends \
      ca-certificates curl tzdata \
    && rm -rf /var/lib/apt/lists/*
WORKDIR /app
ENV TZ=Asia/Manila \
    ARTEX_LLM_STRICT_NO_FALLBACK=true
COPY --from=go-builder /out/artex /app/artex
COPY start.sh /app/start.sh
RUN chmod +x /app/artex /app/start.sh
COPY skills/ /app/skills/
VOLUME ["/app/data"]
EXPOSE 8787 8788
ENTRYPOINT ["/app/start.sh"]
CMD ["-addr", ":8787", "-proxy", ":8788"]
