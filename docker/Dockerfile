# Goploy multi-arch Docker image (linux/amd64, linux/arm64)
# Database schema is initialized automatically on first startup (see database/sqlite/goploy.sql and database/mysql/goploy.sql).
FROM alpine:3.21

LABEL maintainer="zhenorzz@gmail.com" \
      org.opencontainers.image.source="https://github.com/zhenorzz/goploy"

ARG GOPLOY_VER=v1.20.2
ARG TARGETARCH=amd64
ARG ALPINE_MIRROR=""

ENV GOPLOY_VER=${GOPLOY_VER} \
    TZ=UTC

RUN set -eux; \
    if [ -n "${ALPINE_MIRROR}" ]; then \
      sed -i "s|dl-cdn.alpinelinux.org|${ALPINE_MIRROR}|g" /etc/apk/repositories; \
    fi; \
    apk add --no-cache \
      openssh-client \
      ca-certificates \
      sshpass \
      bash \
      git \
      rsync \
      tzdata \
      curl; \
    git config --global pull.rebase false; \
    mkdir -p /opt/goploy/repository; \
    case "${TARGETARCH}" in \
      amd64) BIN_NAME="goploy" ;; \
      arm64) BIN_NAME="goploy_arm64" ;; \
      *) echo "Unsupported TARGETARCH: ${TARGETARCH}" >&2; exit 1 ;; \
    esac; \
    curl -fsSL --retry 3 --retry-delay 2 \
      "https://github.com/zhenorzz/goploy/releases/download/${GOPLOY_VER}/${BIN_NAME}" \
      -o /opt/goploy/goploy; \
    chmod 0755 /opt/goploy/goploy

EXPOSE 80

VOLUME ["/opt/goploy/repository"]

WORKDIR /opt/goploy

ENTRYPOINT ["/opt/goploy/goploy", "--asset-dir=/opt/goploy/repository"]
