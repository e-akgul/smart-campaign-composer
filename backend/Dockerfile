# Backend images: one Go build, several runtime targets.
# Build context is the repository root; backend/Dockerfile.dockerignore is an
# allow-list. Base images are pinned by multi-arch index digest (amd64 + arm64).
ARG GO_IMAGE=golang:1.27.4-trixie@sha256:430985542100b871e108ccc00e8dcc5eef08ca14ee5825e98ebf563d8ffec4ee
ARG RUNTIME_IMAGE=gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5
ARG GOLANGCI_IMAGE=golangci/golangci-lint:v2.15.0@sha256:fbfcfd12a6f8d7f1b97b3362ca80fc2a244d46863148c73cb88e7793af96c481

FROM ${GOLANGCI_IMAGE} AS golangci

# Modules go into the image layer (not a cache mount): the offline test
# sandbox must compile without network access.
FROM --platform=$BUILDPLATFORM ${GO_IMAGE} AS modules
ENV GOTOOLCHAIN=local GOFLAGS=-mod=readonly
WORKDIR /src/backend
COPY backend/go.mod backend/go.sum ./
RUN go mod download && go mod verify

# Cross-compiles on the build platform; CGO is off, so an amd64 image builds
# at native speed on an arm64 machine.
FROM modules AS build
ARG TARGETOS TARGETARCH
COPY backend/ ./
RUN --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -buildvcs=false -ldflags='-s -w' -o /out/ ./cmd/...

# Distroless: no shell, uid 65532. Healthchecks use the probe binary.
FROM ${RUNTIME_IMAGE} AS runtime-base
COPY --from=build /out/probe /usr/local/bin/probe
USER 65532:65532

FROM runtime-base AS mock-provider
COPY --from=build /out/mock-provider /usr/local/bin/mock-provider
ENTRYPOINT ["/usr/local/bin/mock-provider"]

FROM runtime-base AS mock-llm
COPY --from=build /out/mock-llm /usr/local/bin/mock-llm
ENTRYPOINT ["/usr/local/bin/mock-llm"]

FROM runtime-base AS tools
COPY --from=build /out/scrub /out/docscheck /usr/local/bin/

# Tests run on the target platform: the race detector needs cgo and glibc.
# This image is ephemeral and runs as root so GOCACHE is writable.
FROM ${GO_IMAGE} AS test
ENV GOTOOLCHAIN=local GOPROXY=off GOFLAGS=-mod=readonly CGO_ENABLED=1
WORKDIR /src/backend
COPY --from=modules /go/pkg/mod /go/pkg/mod
COPY backend/go.mod backend/go.sum ./
# Precompile the standard library and the dependencies with -race into the
# image. This layer changes only with go.mod, so code edits do not add
# hundreds of megabytes of build cache per rebuild; our own packages compile
# when the tests run.
RUN go build -race std && \
    go build -race github.com/jackc/pgx/v5/... github.com/pressly/goose/v3 go.yaml.in/yaml/v3 \
        github.com/anthropics/anthropic-sdk-go/v2 github.com/anthropics/anthropic-sdk-go/v2/option \
        golang.org/x/text/unicode/norm
COPY backend/ ./
# Proves at build time that everything compiles offline. The cache mount keeps
# this build output out of the image.
RUN --mount=type=cache,target=/root/.cache/go-build go vet ./... && go test -count=1 -run '^$' ./...
# Repository files for the policy tests, copied last so that doc edits do not
# invalidate the compiled layers.
COPY compose.yaml compose.test.yaml .env.example .gitignore Makefile README.md CLAUDE.md DECISIONS.md /src/
COPY docs/ /src/docs/
COPY ai-sessions/ /src/ai-sessions/
COPY .claude/ /src/.claude/
COPY web/Dockerfile web/.dockerignore web/package.json /src/web/
COPY web/e2e/Dockerfile web/e2e/.dockerignore /src/web/e2e/
COPY .github/ /src/.github/
COPY .githooks/ /src/.githooks/
COPY scripts/ /src/scripts/
COPY web/nginx/ /src/web/nginx/
# Text vectors shared with the web tests (textx, R8b).
COPY web/src/shared/ /src/web/src/shared/
# Turkish error texts, checked against the error registry (Y24).
COPY web/src/i18n/ /src/web/src/i18n/
CMD ["go", "test", "-race", "-count=1", "-timeout=5m", "./..."]

FROM test AS lint
COPY --from=golangci /usr/bin/golangci-lint /usr/local/bin/golangci-lint
CMD ["golangci-lint", "run", "./..."]

# Default target: the application binary (scc api | worker | migrate-seed).
FROM runtime-base AS app
COPY --from=build /out/scc /usr/local/bin/scc
ENTRYPOINT ["/usr/local/bin/scc"]
