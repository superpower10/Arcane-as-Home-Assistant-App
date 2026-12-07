# Arcane image version maintained by the update workflow.
ARG ARCANE_VERSION=3.2.1

FROM --platform=$BUILDPLATFORM golang:1.26-alpine AS sidebar
ARG TARGETOS
ARG TARGETARCH
WORKDIR /src
COPY sidebar.go ./
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -o /sidebar sidebar.go

FROM ghcr.io/getarcaneapp/manager:v${ARCANE_VERSION}
COPY --from=sidebar /sidebar /app/sidebar
CMD ["/app/sidebar"]
