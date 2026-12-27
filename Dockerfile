# syntax=docker/dockerfile:1

# The build stage runs on the build machine and cross-compiles for the target,
# so the arm64 image needs no emulation.
FROM --platform=$BUILDPLATFORM golang:1.27.5-alpine AS build
ARG TARGETOS
ARG TARGETARCH
ARG VERSION=dev
ENV CGO_ENABLED=0
WORKDIR /src

# Dependencies first, so this layer is reused until go.mod or go.sum change.
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

COPY . .
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    sh scripts/build-wasm.sh \
 && GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath \
        -ldflags "-s -w -X main.version=${VERSION}" \
        -o /out/mtx-ui ./cmd/mtx-ui

# The data folder is created here because distroless has no shell to make it.
RUN install -d -m 0700 -o 65532 -g 65532 /out/data

# Distroless static image: no shell, no package manager, runs as uid 65532.
FROM gcr.io/distroless/static-debian13:nonroot
ARG VERSION=dev
LABEL org.opencontainers.image.title="mtx-ui" \
      org.opencontainers.image.description="A secure web UI for MediaMTX, in one binary." \
      org.opencontainers.image.source="https://github.com/Khuirul-Huda/mediamtx-web-ui" \
      org.opencontainers.image.licenses="AGPL-3.0-only" \
      org.opencontainers.image.version="${VERSION}"

COPY --from=build /out/mtx-ui /mtx-ui
COPY --from=build --chown=65532:65532 /out/data /data

ENV MTXUI_DATA=/data
VOLUME /data
USER nonroot
EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
    CMD ["/mtx-ui", "healthcheck"]

ENTRYPOINT ["/mtx-ui"]
CMD ["serve"]
