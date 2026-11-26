# The Supervisor passes config.yaml's version as BUILD_VERSION.
ARG BUILD_VERSION
FROM ghcr.io/getarcaneapp/manager:v${BUILD_VERSION}
