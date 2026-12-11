# Arcane image version maintained by the update workflow.
ARG ARCANE_VERSION=3.3.1

FROM --platform=$BUILDPLATFORM golang:1.26-alpine AS ingress
ARG TARGETOS
ARG TARGETARCH
WORKDIR /src
COPY entrypoint.go ingress.go ./
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -o /arcane-ingress entrypoint.go ingress.go

FROM ghcr.io/getarcaneapp/manager:v${ARCANE_VERSION}
COPY --from=ingress /arcane-ingress /app/arcane-ingress
CMD ["/app/arcane-ingress"]
