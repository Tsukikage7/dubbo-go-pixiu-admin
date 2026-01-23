#
# Licensed to the Apache Software Foundation (ASF) under one
# or more contributor license agreements.  See the NOTICE file
# distributed with this work for additional information
# regarding copyright ownership.  The ASF licenses this file
# to you under the Apache License, Version 2.0 (the
# "License"); you may not use this file except in compliance
# with the License.  You may obtain a copy of the License at
#
#   http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing,
# software distributed under the License is distributed on an
# "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY
# KIND, either express or implied.  See the License for the
# specific language governing permissions and limitations
# under the License.
#

# Build stage
FROM golang:1.25-alpine AS builder

WORKDIR /build

# Install build dependencies
RUN apk add --no-cache git make

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build backend
RUN cd cmd/admin && go build -o /build/dubbo-go-pixiu-admin main.go

# Build frontend stage
FROM node:22-alpine AS frontend-builder

WORKDIR /build

# Install pnpm
RUN npm install -g pnpm

# Copy frontend files
COPY web/package.json web/pnpm-lock.yaml ./

# Install dependencies
RUN pnpm install --frozen-lockfile

# Copy source
COPY web/src ./src
COPY web/public ./public
COPY web/tsconfig.json web/vite.config.ts web/postcss.config.js web/tailwind.config.js ./

# Build frontend
RUN pnpm build

# Runtime stage
FROM alpine:latest

WORKDIR /app

# Install runtime dependencies
RUN apk add --no-cache ca-certificates tzdata

# Copy binary from builder
COPY --from=builder /build/dubbo-go-pixiu-admin /app/

# Copy frontend dist from frontend builder
COPY --from=frontend-builder /build/dist /app/web/dist

# Copy config template
COPY configs/admin_config.yaml /app/configs/

# Create non-root user
RUN addgroup -g 1000 pixiu && \
    adduser -D -u 1000 -G pixiu pixiu && \
    chown -R pixiu:pixiu /app

USER pixiu

# Expose port
EXPOSE 18080

# Health check
HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:18080/api/health || exit 1

# Run application
ENTRYPOINT ["/app/dubbo-go-pixiu-admin"]
CMD ["-config", "/app/configs/admin_config.yaml"]
