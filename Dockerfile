# syntax=docker/dockerfile:1

FROM --platform=$BUILDPLATFORM golang:1.27-bookworm AS build

WORKDIR /src
ENV CGO_ENABLED=0 \
    GOFLAGS=-mod=vendor \
    GOPROXY=off

ARG TARGETOS
ARG TARGETARCH
ARG TARGETVARIANT
ARG VERSION=dev

COPY go.mod go.sum ./
COPY vendor/ ./vendor/
COPY cmd/ ./cmd/
COPY internal/ ./internal/
RUN GOOS="$TARGETOS" GOARCH="$TARGETARCH" GOARM="${TARGETVARIANT#v}" \
    go build -trimpath -buildvcs=false \
    -ldflags="-s -w -X github.com/mob3net/mob3/v7/internal/app.Version=${VERSION}" \
    -o /out/mob3 ./cmd/mob3

FROM alpine:3.25

LABEL org.opencontainers.image.title="MOB3" \
      org.opencontainers.image.description="A small terminal web browser" \
      org.opencontainers.image.licenses="AGPL-3.0-only" \
      org.opencontainers.image.source="https://github.com/mob3net/mob3"

RUN adduser -D -H -u 10001 mob3

COPY --from=build /out/mob3 /usr/local/bin/mob3
COPY LICENSE THIRD_PARTY_NOTICES /usr/share/doc/mob3/

USER mob3
ENTRYPOINT ["/usr/local/bin/mob3"]
