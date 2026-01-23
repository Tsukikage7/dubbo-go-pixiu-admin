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

cur_mkfile := $(abspath $(lastword $(MAKEFILE_LIST)))
currentPath := $(patsubst %/, %, $(dir $(cur_mkfile)))
adminPath := /cmd/admin/
mainPath := $(currentPath)$(adminPath)
binPath := $(currentPath)/bin
VERSION = $(shell git describe --abbrev=0 --tags $(git rev-list --tags --max-count=1) || echo "0.0.1")

targetName := dubbo-go-pixiu-admin

config-path:=${config-path}
ifeq (,$(config-path))
config-path = configs/admin_config.yaml
endif

os := $(shell go env GOOS)
ifeq (windows,$(os))
	targetName = dubbo-go-pixiu-admin.exe
endif

.PHONY: wire
wire:
	@which wire > /dev/null || (echo "Installing wire..." && go install github.com/google/wire/cmd/wire@latest)
	wire ./cmd/admin/

.PHONY: build
build: wire
	@mkdir -p $(binPath)
	cd $(mainPath) && go build -o $(binPath)/$(targetName) .

.PHONY: run
run: build
	$(binPath)/$(targetName) -config $(config-path)

.PHONY: admin-dev
admin-dev:
	@which air > /dev/null || (echo "Installing air..." && go install github.com/air-verse/air@latest)
	air

.PHONY: license-check-util
license-check-util:
	go install github.com/lsm-dev/license-header-checker/cmd/license-header-checker@latest

.PHONY: license-check
license-check:
	license-header-checker -v -a -r -i vendor -i .github/actions -i web/node_modules /tmp/tools/license/license.txt . go

.PHONY: fmt
fmt:
	gofmt -w $(shell find . -name "*.go" -type f -not -path "./vendor/*" -not -path "./.git/*")

.PHONY: fmt-check
fmt-check:
	@test -z "$$(gofmt -l $(shell find . -name "*.go" -type f -not -path "./vendor/*" -not -path "./.git/*"))" || (echo "Code is not formatted. Run 'make fmt' to fix." && exit 1)

.PHONY: lint
lint:
	@which golangci-lint > /dev/null || (echo "Installing golangci-lint..." && go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest)
	golangci-lint run ./...

.PHONY: test
test:
	go test ./internal/... -gcflags=-l -coverprofile=coverage.txt -covermode=atomic

.PHONY: clean
clean:
	@rm -rf $(binPath)
	@rm -rf ./tmp
	@rm -rf ./web/dist

.PHONY: web-install
web-install:
	cd web && pnpm install

.PHONY: web-build
web-build:
	cd web && pnpm run build

.PHONY: web-dev
web-dev:
	cd web && pnpm run dev

.PHONY: import-format
import-format: check-import-format
	@imports-formatter -bl=false -module=github.com/apache/dubbo-go-pixiu-admin

.PHONY: check-import-format
check-import-format:
	@type imports-formatter >/dev/null 2>&1 || echo "imports-formatter is not installed, please install it first by run 'go install github.com/dubbogo/tools/cmd/imports-formatter@latest'"

.PHONY: all
all: web-build build

.PHONY: docker-up
docker-up:
	docker-compose up -d

.PHONY: docker-down
docker-down:
	docker-compose down

.PHONY: docker-logs
docker-logs:
	docker-compose logs -f

.PHONY: docker-ps
docker-ps:
	docker-compose ps

.PHONY: etcd-init
etcd-init:
	@echo "Initializing etcd with test data..."
	@./scripts/init/etcd-init.sh

.PHONY: help
help:
	@echo "Available targets:"
	@echo "  wire             - Generate wire dependency injection code"
	@echo "  build            - Build the admin binary (runs wire first)"
	@echo "  run              - Build and run the admin server"
	@echo "  admin-dev        - Run backend with hot reload (using air)"
	@echo "  fmt              - Format Go code"
	@echo "  fmt-check        - Check if Go code is formatted"
	@echo "  lint             - Run golangci-lint"
	@echo "  test             - Run tests"
	@echo "  clean            - Clean build artifacts"
	@echo "  license-check    - Check license headers"
	@echo "  web-install      - Install frontend dependencies"
	@echo "  web-build        - Build frontend"
	@echo "  web-dev          - Start frontend dev server"
	@echo "  import-format    - Format import statements"
	@echo "  docker-up        - Start etcd and MySQL with Docker Compose"
	@echo "  docker-down      - Stop Docker Compose services"
	@echo "  docker-logs      - View Docker Compose logs"
	@echo "  docker-ps        - Show Docker Compose service status"
	@echo "  etcd-init        - Initialize etcd with test data"
	@echo "  all              - Build both frontend and backend"
	@echo "  help             - Show this help message"
