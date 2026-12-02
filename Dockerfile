# hop and session-manager-plugin on scratch: two static Go binaries, the root
# certificates and a non-root user. No shell, no package manager, no OpenSSL, no
# BusyBox: nothing an image scanner can flag but the two binaries themselves. Build
# images are Alpine, pinned by digest; Dependabot proposes the updates.

FROM --platform=$BUILDPLATFORM golang:1.27.4-alpine3.24@sha256:70bd7ddea8b6cbe5d6943cde279d6b67feb10cc924fb9100d1d8757c1575b280 AS hop
ARG TARGETOS TARGETARCH VERSION=dev
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download && go mod verify
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath \
      -ldflags "-s -w -X github.com/morganseznec/hop/internal/cli.version=${VERSION}" \
      -o /out/hop ./cmd/hop

# The plugin is built from its tagged sources rather than taken from AWS's packages:
# a static binary, the current Go toolchain, and a commit checked below.
FROM --platform=$BUILDPLATFORM golang:1.27.4-alpine3.24@sha256:70bd7ddea8b6cbe5d6943cde279d6b67feb10cc924fb9100d1d8757c1575b280 AS plugin
ARG TARGETOS TARGETARCH
ARG PLUGIN_TAG=1.2.896.0
ARG PLUGIN_COMMIT=6430675a44032a551be1937fb27a2d3fdfeb27f7
RUN apk add --no-cache git
RUN git clone --depth 1 --branch "${PLUGIN_TAG}" https://github.com/aws/session-manager-plugin.git /plugin \
 && test "$(git -C /plugin rev-parse HEAD)" = "${PLUGIN_COMMIT}"
WORKDIR /plugin
# Upstream builds in GOPATH mode with vendored dependencies (see its makefile).
ENV GO111MODULE=off GOPATH=/gopath:/plugin/vendor
RUN mkdir -p /gopath/src/github.com/aws/session-manager-plugin \
 && cp -r src /gopath/src/github.com/aws/session-manager-plugin/ \
 && CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags "-s -w" \
      -o /out/session-manager-plugin ./src/sessionmanagerplugin-main/main.go

# The files of the final image: certificates, a passwd entry for the non-root user,
# its home, and /tmp. The certificates come from Alpine's package, upgraded first.
FROM --platform=$BUILDPLATFORM golang:1.27.4-alpine3.24@sha256:70bd7ddea8b6cbe5d6943cde279d6b67feb10cc924fb9100d1d8757c1575b280 AS rootfs
RUN apk upgrade --no-cache \
 && apk add --no-cache ca-certificates \
 && mkdir -p /rootfs/etc/ssl/certs /rootfs/home/hop/.aws /rootfs/tmp/hop \
 && cp /etc/ssl/certs/ca-certificates.crt /rootfs/etc/ssl/certs/ \
 && echo 'hop:x:65532:65532:hop:/home/hop:/sbin/nologin' > /rootfs/etc/passwd \
 && echo 'hop:x:65532:' > /rootfs/etc/group \
 && chown -R 65532:65532 /rootfs/home/hop \
 && chmod 1777 /rootfs/tmp /rootfs/tmp/hop

FROM scratch
LABEL org.opencontainers.image.title="hop" \
      org.opencontainers.image.description="Reach any EC2 instance in any of your AWS accounts through Session Manager" \
      org.opencontainers.image.source="https://github.com/morganseznec/hop" \
      org.opencontainers.image.licenses="MIT"
COPY --from=rootfs /rootfs/ /
COPY --from=plugin /out/session-manager-plugin /usr/local/bin/session-manager-plugin
COPY --from=hop /out/hop /usr/local/bin/hop
USER 65532:65532
# Cache and state go to /tmp/hop, so the image also runs as the host user
# (--user "$(id -u):$(id -g)"), which is what makes a mounted ~/.aws readable on Linux.
# /tmp/hop is world-writable with the sticky bit, like /tmp: a new named volume mounted
# there copies that mode, so any user can keep its cache in it.
ENV HOME=/home/hop \
    PATH=/usr/local/bin \
    XDG_CACHE_HOME=/tmp/hop/cache \
    XDG_STATE_HOME=/tmp/hop/state
WORKDIR /tmp
ENTRYPOINT ["/usr/local/bin/hop"]
