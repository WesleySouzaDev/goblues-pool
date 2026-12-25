# syntax=docker/dockerfile:1

ARG GO_VERSION=1.26.3

# ---------------------------------------------------------------------------
# build: compiles a static binary (pure Go SQLite, no CGO).
# Runs on the host platform and cross-compiles to the target, so multi-arch
# builds (amd64/arm64) need no emulation.
# ---------------------------------------------------------------------------
FROM --platform=$BUILDPLATFORM golang:${GO_VERSION}-alpine AS build
WORKDIR /src

ENV CGO_ENABLED=0 \
    GOTOOLCHAIN=local

# Dependencies first: this layer is reused while go.mod/go.sum do not change.
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

COPY . .

ARG TARGETOS TARGETARCH
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags="-s -w" -o /out/server . \
 && mkdir -p /out/db

# ---------------------------------------------------------------------------
# test: `docker build --target test .` runs the suite inside the build image.
# ---------------------------------------------------------------------------
FROM build AS test
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go vet ./... && go test ./...

# ---------------------------------------------------------------------------
# final: only the binary. No shell, no package manager, non-root user.
# distroless/static ships CA certificates, tzdata and /etc/passwd.
# ---------------------------------------------------------------------------
FROM gcr.io/distroless/static-debian12:nonroot AS final
WORKDIR /app

COPY --from=build /out/server /app/server
# Owned by nonroot so a named volume mounted here inherits writable permissions.
COPY --from=build --chown=nonroot:nonroot /out/db /app/db

ENV PORT=8080 \
    DB_PATH=/app/db/main.db \
    GIN_MODE=release

EXPOSE 8080
USER nonroot:nonroot

# The image has no curl: the binary checks itself.
HEALTHCHECK --interval=30s --timeout=5s --start-period=5s --retries=3 \
    CMD ["/app/server", "healthcheck"]

ENTRYPOINT ["/app/server"]
