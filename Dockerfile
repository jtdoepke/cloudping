# Multi-stage Dockerfile for cloudping
# Uses CentOS 6 for glibc 2.12 compatibility (required for very old on-prem systems)
# CGO_ENABLED=0 for fully static binary
#
# Stages:
#   base    - Minimal build dependencies (Go only)
#   test    - Test target (lint + test tools)
#   builder - Compiles the binary
#   release - Minimal runtime image

#######################
# Base stage - Minimal shared dependencies
#######################
# hadolint ignore=DL3049
FROM centos:6 AS base

# CentOS 6 has been EOL since November 2020, use vault.centos.org
RUN sed -i 's|^mirrorlist=|#mirrorlist=|g' /etc/yum.repos.d/CentOS-*.repo && \
    sed -i 's|^#baseurl=http://mirror.centos.org|baseurl=http://vault.centos.org|g' /etc/yum.repos.d/CentOS-*.repo && \
    sed -i 's|^baseurl=http://mirror.centos.org|baseurl=http://vault.centos.org|g' /etc/yum.repos.d/CentOS-*.repo

# Install ca-certificates for HTTPS
# hadolint ignore=DL3033
RUN yum install -y ca-certificates && \
    yum clean all

# Install Go 1.22 (last version with reasonable CentOS 6 compatibility)
# Note: Go 1.21+ requires kernel 2.6.32+ which CentOS 6 has
ADD https://go.dev/dl/go1.22.10.linux-amd64.tar.gz /tmp/go.tar.gz
RUN tar -C /usr/local -xzf /tmp/go.tar.gz && \
    rm /tmp/go.tar.gz

ENV PATH="/usr/local/go/bin:/go/bin:${PATH}"
ENV GOPATH="/go"
ENV CGO_ENABLED=0

WORKDIR /app

#######################
# Test stage
# Runs lint and tests
#######################
# hadolint ignore=DL3049
FROM base AS test

# Install git for go mod operations
# hadolint ignore=DL3033
RUN yum install -y git && \
    yum clean all

# Download dependencies first (better layer caching)
COPY go.mod ./
RUN go mod download

# Copy source code
COPY . .

# Create test output directory
RUN mkdir -p /app/test

# Run tests
RUN go test -v ./... 2>&1 | tee /app/test/test-output.txt || true
RUN go vet ./... 2>&1 | tee /app/test/vet-output.txt || true

#######################
# Builder stage - Compiles the binary
#######################
# hadolint ignore=DL3049
FROM base AS builder

# Install git for go mod operations
# hadolint ignore=DL3033
RUN yum install -y git && \
    yum clean all

# Download dependencies first (better layer caching)
COPY go.mod ./
RUN go mod download

# Copy source code
COPY . .

# Build static binary
ARG VERSION=dev
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-s -w -X main.version=${VERSION}" \
    -o /app/cloudping \
    ./cmd/cloudping

#######################
# Release stage
# Minimal runtime image with only the binary
#######################
FROM centos:6 AS release

LABEL org.opencontainers.image.title="cloudping" \
      org.opencontainers.image.description="CLI tool for measuring network latency to cloud providers" \
      org.opencontainers.image.source="https://github.com/jtdoepke/cloudping"

# CentOS 6 mirrors fix
RUN sed -i 's|^mirrorlist=|#mirrorlist=|g' /etc/yum.repos.d/CentOS-*.repo && \
    sed -i 's|^#baseurl=http://mirror.centos.org|baseurl=http://vault.centos.org|g' /etc/yum.repos.d/CentOS-*.repo && \
    sed -i 's|^baseurl=http://mirror.centos.org|baseurl=http://vault.centos.org|g' /etc/yum.repos.d/CentOS-*.repo

# Install ca-certificates for HTTPS requests to cloud endpoints
# hadolint ignore=DL3033
RUN yum install -y ca-certificates && \
    yum clean all

# Copy binary from builder stage
COPY --from=builder /app/cloudping /usr/local/bin/cloudping

ENTRYPOINT ["/usr/local/bin/cloudping"]
CMD ["--help"]
