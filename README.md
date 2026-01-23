# Pixiu-Admin

**English** | [中文](README_CN.md)

**Pixiu-Admin** is a management platform for the [Apache Dubbo Pixiu](https://github.com/apache/dubbo-go-pixiu) gateway, providing centralized configuration, monitoring, and management via a modern web UI and RESTful API.

For API documentation, see [API.md](API.md).

## Architecture

### Technology Stack

| Component | Technology |
|-----------|------------|
| Frontend | React 18 + TypeScript + Vite + Ant Design 5 |
| Backend | Go 1.25+ + Gin + GORM + Google Wire |
| Config Store | etcd 3.5+ |
| User Store | MySQL 8.0+ |
| Authentication | JWT |

### Project Structure

```
dubbo-go-pixiu-admin/
├── cmd/admin/                  # Application entry point
│   ├── main.go                 # Main entry
│   ├── wire.go                 # Wire dependency injection
│   └── wire_gen.go             # Wire generated code
├── configs/                    # Configuration files
├── internal/                   # Internal packages
│   ├── app/                    # App initialization & providers
│   ├── config/                 # Configuration structs
│   ├── handler/                # HTTP handlers (Gin)
│   ├── model/                  # Domain models
│   ├── pkg/                    # Internal shared packages
│   │   ├── errors/             # Error handling
│   │   ├── i18n/               # Internationalization
│   │   ├── middleware/         # HTTP middlewares
│   │   ├── response/           # Response utilities
│   │   └── util/               # Utility functions
│   ├── repository/             # Data access layer (etcd + MySQL)
│   ├── server/                 # HTTP & xDS server
│   ├── service/                # Business logic layer
│   └── xds/                    # xDS protocol support
├── scripts/                    # Scripts
└── web/                        # Frontend application
    ├── src/
    │   ├── api/                # API client (axios)
    │   ├── components/         # Reusable components
    │   ├── pages/              # Page components
    │   ├── layouts/            # Layout components
    │   ├── stores/             # State management (Zustand)
    │   ├── locales/            # i18n translations
    │   └── hooks/              # Custom React hooks
    └── vite.config.ts          # Vite configuration
```

## Features

- **Gateway Configuration Management**
  - Cluster management with load balancing and health checks
  - Listener management with multi-protocol support (HTTP/HTTPS/Triple/Dubbo/gRPC)
  - API resource mapping
  - Plugin group management

- **User Management (RBAC)**
  - JWT authentication
  - Role-based access control
  - Fine-grained permission management

- **Modern UI**
  - Responsive design with Ant Design
  - Dark/Light theme support
  - Internationalization (English/Chinese)
  - Wizard-based configuration with form validation
  - Dual-mode editing (Form + YAML)

## Quick Start

### Prerequisites

- Go 1.25+
- Node.js 20+ with pnpm
- Docker & Docker Compose (for dependencies)

### 1. Clone Repository

```bash
git clone https://github.com/apache/dubbo-go-pixiu-admin.git
cd dubbo-go-pixiu-admin
```

### 2. Start Dependencies

```bash
# Start etcd and MySQL
make docker-up

# Wait for services to be ready
make docker-ps

# Initialize etcd with sample data (optional)
make etcd-init
```

### 3. Build and Run

```bash
# Install Go dependencies
go mod download

# Build and run (includes wire generation)
make run

# Or build frontend and backend together
make all
make run
```

### 4. Access Admin UI

Open browser: http://localhost:18080

Default credentials:
- Username: `admin`
- Password: `admin`

## Development

### Backend Development (with hot reload)

```bash
make admin-dev
```

### Frontend Development

```bash
make web-dev
```

Frontend dev server runs at http://localhost:3000 with API proxy to backend.

### Run Tests

```bash
make test
```

## Configuration

Edit `configs/admin_config.yaml`:

```yaml
server:
  port: 18080
  xds-port: 18000

mysql:
  host: localhost
  port: 3306
  username: root
  password: 123456
  database: pixiu_admin

etcd:
  endpoints:
    - localhost:2379
  timeout: 5s
  prefix: /pixiu/config

jwt:
  sign-key: your-secret-key-change-in-production
  expire-hours: 24
```

## Makefile Targets

```bash
make help          # Show all available targets
make wire          # Generate wire dependency injection code
make build         # Build the admin binary
make run           # Build and run the server
make admin-dev     # Run backend with hot reload
make web-dev       # Start frontend dev server
make web-build     # Build frontend for production
make test          # Run tests
make docker-up     # Start etcd and MySQL
make docker-down   # Stop Docker services
make clean         # Clean build artifacts
```

## Integration with Pixiu Gateway

Configure Pixiu to use etcd for dynamic configuration:

```yaml
api_meta_config:
  address: "127.0.0.1:2379"
  api_config_path: "/pixiu/config/api"
```

## License

Apache License 2.0
