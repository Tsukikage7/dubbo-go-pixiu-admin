#!/bin/bash
#
# Licensed to the Apache Software Foundation (ASF) under one or more
# contributor license agreements.  See the NOTICE file distributed with
# this work for additional information regarding copyright ownership.
# The ASF licenses this file to You under the Apache License, Version 2.0
# (the "License"); you may not use this file except in compliance with
# the License.  You may obtain a copy of the License at
#
#     http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.
#

# Integration test script for Pixiu Admin + Pixiu Gateway

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_DIR="$(dirname "$SCRIPT_DIR")"
PIXIU_DIR="${PIXIU_DIR:-$PROJECT_DIR/../dubbo-go-pixiu}"

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

log_info() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

log_warn() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Check prerequisites
check_prerequisites() {
    log_info "Checking prerequisites..."

    if ! command -v docker &> /dev/null; then
        log_error "Docker is not installed"
        exit 1
    fi

    if ! command -v go &> /dev/null; then
        log_error "Go is not installed"
        exit 1
    fi

    if [ ! -d "$PIXIU_DIR" ]; then
        log_warn "Pixiu gateway directory not found at $PIXIU_DIR"
        log_warn "Set PIXIU_DIR environment variable to specify location"
    fi

    log_info "Prerequisites check passed"
}

# Start dependencies (etcd, mysql)
start_dependencies() {
    log_info "Starting dependencies (etcd, mysql)..."
    cd "$PROJECT_DIR"
    docker compose up -d

    log_info "Waiting for services to be ready..."
    sleep 10

    # Check etcd
    until curl -s http://localhost:2379/health > /dev/null 2>&1; do
        log_info "Waiting for etcd..."
        sleep 2
    done
    log_info "etcd is ready"

    # Check mysql
    until docker exec pixiu-admin-mysql mysqladmin ping -h localhost -u root -p123456 --silent > /dev/null 2>&1; do
        log_info "Waiting for mysql..."
        sleep 2
    done
    log_info "mysql is ready"
}

# Initialize sample data
init_sample_data() {
    log_info "Initializing sample data in etcd..."
    cd "$PROJECT_DIR"
    make etcd-init || log_warn "etcd-init failed, continuing..."
}

# Build and start admin
start_admin() {
    log_info "Building and starting admin..."
    cd "$PROJECT_DIR"

    # Build
    go build -o bin/admin ./cmd/admin/

    # Start in background
    ./bin/admin -c configs/admin_config.yaml &
    ADMIN_PID=$!
    echo $ADMIN_PID > /tmp/pixiu-admin.pid

    log_info "Admin started with PID $ADMIN_PID"

    # Wait for admin to be ready
    sleep 5
    until curl -s http://localhost:18080/api/health > /dev/null 2>&1; do
        log_info "Waiting for admin..."
        sleep 2
    done
    log_info "Admin is ready"
}

# Start pixiu gateway
start_pixiu() {
    if [ ! -d "$PIXIU_DIR" ]; then
        log_warn "Skipping pixiu gateway (directory not found)"
        return
    fi

    log_info "Starting Pixiu gateway..."
    cd "$PIXIU_DIR"

    # Copy integration config
    cp "$PROJECT_DIR/configs/pixiu_integration.yaml" configs/

    # Start in background
    ./dubbo-go-pixiu gateway start -c configs/pixiu_integration.yaml &
    PIXIU_PID=$!
    echo $PIXIU_PID > /tmp/pixiu-gateway.pid

    log_info "Pixiu gateway started with PID $PIXIU_PID"

    sleep 5
    log_info "Pixiu gateway is ready"
}

# Run tests
run_tests() {
    log_info "Running integration tests..."

    # Test 1: Admin health check
    log_info "Test 1: Admin health check"
    if curl -s http://localhost:18080/api/health | grep -q "ok"; then
        log_info "✓ Admin health check passed"
    else
        log_error "✗ Admin health check failed"
        return 1
    fi

    # Test 2: Login
    log_info "Test 2: Login"
    TOKEN=$(curl -s -X POST http://localhost:18080/api/auth/login \
        -H "Content-Type: application/json" \
        -d '{"username":"admin","password":"admin"}' | jq -r '.data.token')

    if [ -n "$TOKEN" ] && [ "$TOKEN" != "null" ]; then
        log_info "✓ Login passed"
    else
        log_error "✗ Login failed"
        return 1
    fi

    # Test 3: Get clusters
    log_info "Test 3: Get clusters"
    if curl -s -H "Authorization: Bearer $TOKEN" http://localhost:18080/api/clusters | grep -q "code"; then
        log_info "✓ Get clusters passed"
    else
        log_error "✗ Get clusters failed"
        return 1
    fi

    # Test 4: Get listeners
    log_info "Test 4: Get listeners"
    if curl -s -H "Authorization: Bearer $TOKEN" http://localhost:18080/api/listeners | grep -q "code"; then
        log_info "✓ Get listeners passed"
    else
        log_error "✗ Get listeners failed"
        return 1
    fi

    log_info "All integration tests passed!"
}

# Cleanup
cleanup() {
    log_info "Cleaning up..."

    if [ -f /tmp/pixiu-admin.pid ]; then
        kill $(cat /tmp/pixiu-admin.pid) 2>/dev/null || true
        rm /tmp/pixiu-admin.pid
    fi

    if [ -f /tmp/pixiu-gateway.pid ]; then
        kill $(cat /tmp/pixiu-gateway.pid) 2>/dev/null || true
        rm /tmp/pixiu-gateway.pid
    fi

    cd "$PROJECT_DIR"
    docker compose down -v 2>/dev/null || true

    log_info "Cleanup complete"
}

# Main
main() {
    trap cleanup EXIT

    check_prerequisites
    start_dependencies
    init_sample_data
    start_admin
    start_pixiu
    run_tests

    log_info "Integration test completed successfully!"
}

# Parse arguments
case "${1:-}" in
    --cleanup-only)
        cleanup
        ;;
    --deps-only)
        check_prerequisites
        start_dependencies
        init_sample_data
        log_info "Dependencies started. Press Ctrl+C to stop."
        tail -f /dev/null
        ;;
    *)
        main
        ;;
esac
