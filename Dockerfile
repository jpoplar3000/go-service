# syntax=docker/dockerfile:1

# ---- build ----------------------------------------------------------------
# Runs on the build host's native platform and cross-compiles, so multi-arch
# builds don't need QEMU emulation for the Go compiler.
FROM --platform=$BUILDPLATFORM golang:1.27-trixie AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download

COPY . .
ARG TARGETOS TARGETARCH
ARG VERSION=dev COMMIT=none DATE=unknown
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath \
      -ldflags "-s -w \
        -X github.com/jpoplar3000/go-service/internal/version.Version=${VERSION} \
        -X github.com/jpoplar3000/go-service/internal/version.Commit=${COMMIT} \
        -X github.com/jpoplar3000/go-service/internal/version.Date=${DATE}" \
      -o /out/go-service ./cmd/go-service

# ---- runtime --------------------------------------------------------------
# Distroless: no shell or package manager, runs as non-root (UID 65532).
FROM gcr.io/distroless/static-debian13:nonroot

LABEL org.opencontainers.image.source="https://github.com/jpoplar3000/go-service" \
      org.opencontainers.image.description="Twelve-factor Go HTTP service" \
      org.opencontainers.image.licenses="MIT"

COPY --from=build /out/go-service /go-service
USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/go-service"]
