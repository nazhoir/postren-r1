FROM golang:1.27.4 AS tools

ARG TAILWIND_VERSION=v4.3.3
ARG TAILWIND_SHA256_X64=dc61b3ac6b8c9ca874c0cc4c57b2409791a64c5540404ca5f5367360babc313a
ARG TAILWIND_SHA256_ARM64=55fd0b241214eff3de1e8ee4f22796662f2d2e7a49bcfca7477cfd0bac398195

RUN set -eux; \
    ARCH="$(uname -m)"; \
    case "$ARCH" in \
      x86_64)  TAILWIND_ARCH="x64";   TAILWIND_SHA256="${TAILWIND_SHA256_X64}" ;; \
      aarch64) TAILWIND_ARCH="arm64"; TAILWIND_SHA256="${TAILWIND_SHA256_ARM64}" ;; \
      *) echo "Unsupported architecture: $ARCH" >&2; exit 1 ;; \
    esac; \
    wget -q -O /usr/local/bin/tailwindcss \
      "https://github.com/tailwindlabs/tailwindcss/releases/download/${TAILWIND_VERSION}/tailwindcss-linux-${TAILWIND_ARCH}"; \
    echo "${TAILWIND_SHA256}  /usr/local/bin/tailwindcss" | sha256sum -c -; \
    chmod +x /usr/local/bin/tailwindcss

RUN go install github.com/go-task/task/v3/cmd/task@v3.52.0

FROM tools AS build
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN set -eux; \
    tailwindcss -i ./packages/ui/styles/globals.css -o ./apps/web/assets/css/output.css --minify; \
    (cd apps/web && go tool shadcn-templ bundle); \
    go tool templ generate -path .; \
    CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/app ./apps/web

FROM alpine:3.21 AS runtime

RUN apk add --no-cache ca-certificates tzdata && \
    adduser -D -u 10001 -H appuser

WORKDIR /app
COPY --from=build --chown=10001:10001 /out/app ./app

USER 10001:10001
ENV PORT=8090
EXPOSE 8090

HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 \
  CMD wget -q --spider http://127.0.0.1:8090/healthz || exit 1

ENTRYPOINT ["./app"]
