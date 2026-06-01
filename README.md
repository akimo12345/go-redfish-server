# Go Redfish Mock Server

A lightweight **DMTF Redfish API** mock server written in Go, simulating a BMC (Baseboard Management Controller). Designed for development, testing, and learning Redfish protocol interactions without requiring real hardware.

## Features

- **Full Redfish Service Root** - Standard entry point for API discovery
- **Computer Systems** - Power state management with Reset actions (On/ForceOff/GracefulShutdown/ForceRestart/GracefulRestart/PowerCycle)
- **Chassis & Sensors** - Simulated temperature and fan sensors with dynamic readings
- **Managers** - BMC manager resource with firmware info
- **Account Service** - User CRUD with role-based access control (Administrator/Operator/ReadOnly)
- **Session Service** - Token-based authentication via X-Auth-Token header
- **Event Service (SSE)** - Real-time Server-Sent Events for power state changes
- **Swagger UI** - Interactive API documentation at `/swagger/index.html`
- **YAML Configuration** - Externalized config via `etc/config.yaml`

## Quick Start

### Prerequisites

- Go 1.22+
- (Optional) Docker & Docker Compose

### Run with Go

```bash
# Clone the repository
git clone https://github.com/akimo12345/go-redfish-server.git
cd go-redfish-server

# Start the server (using go run)
make start

# Or build and run
make run
```

### Run with Docker

```bash
make docker
```

The server starts on **http://localhost:8443** by default.

## Usage

### Makefile Targets

| Target   | Description                            |
|----------|----------------------------------------|
| `start`  | Run with `go run main.go serve`        |
| `build`  | Compile binary to `bin/redfish-server` |
| `run`    | Build and run the binary               |
| `dev`    | Run with `go run . serve`              |
| `test`   | Quick curl test to Service Root        |
| `docker` | Start with Docker Compose              |
| `clean`  | Remove build artifacts                 |

### CLI Options

```bash
# Start with default config (etc/config.yaml)
./bin/redfish-server serve

# Specify a custom config file
./bin/redfish-server serve -c /path/to/custom.yaml

# Show version
./bin/redfish-server version
```

### Authentication

1. **Login** - Obtain a session token:

```bash
curl -X POST http://localhost:8443/redfish/v1/SessionService/Sessions \
  -H "Content-Type: application/json" \
  -d '{"UserName": "admin", "Password": "Passw0rd!"}' -i
```

Response header contains: `X-Auth-Token: <token>`

2. **Use token** for subsequent requests:

```bash
curl http://localhost:8443/redfish/v1/Systems \
  -H "X-Auth-Token: <token>"
```

### Default Credentials

| Username | Password  | Role          |
|----------|-----------|---------------|
| admin    | Passw0rd! | Administrator |

### Swagger UI

Open **http://localhost:8443/swagger/index.html** in your browser to explore and test all API endpoints interactively.

## API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET    | /redfish/v1 | Service Root |
| POST   | /redfish/v1/SessionService/Sessions | Login (create session) |
| GET    | /redfish/v1/Systems | List computer systems |
| GET    | /redfish/v1/Systems/{id} | Get system details |
| POST   | /redfish/v1/Systems/{id}/Actions/ComputerSystem.Reset | Power action |
| GET    | /redfish/v1/Managers | List managers |
| GET    | /redfish/v1/Managers/{id} | Get manager details |
| GET    | /redfish/v1/Chassis | List chassis |
| GET    | /redfish/v1/Chassis/{id} | Get chassis details |
| GET    | /redfish/v1/Chassis/{id}/Sensors | List sensors |
| GET    | /redfish/v1/Chassis/{id}/Sensors/{sensorId} | Get sensor reading |
| GET    | /redfish/v1/AccountService | Account service info |
| GET    | /redfish/v1/AccountService/Accounts | List accounts |
| POST   | /redfish/v1/AccountService/Accounts | Create account |
| GET    | /redfish/v1/AccountService/Accounts/{id} | Get account |
| PATCH  | /redfish/v1/AccountService/Accounts/{id} | Update account |
| DELETE | /redfish/v1/AccountService/Accounts/{id} | Delete account |
| GET    | /redfish/v1/SessionService | Session service info |
| GET    | /redfish/v1/SessionService/Sessions | List sessions |
| DELETE | /redfish/v1/SessionService/Sessions/{id} | Logout (delete session) |
| GET    | /redfish/v1/EventService | Event service info |
| GET    | /redfish/v1/EventService/SSE | Server-Sent Events stream |

> All endpoints except Service Root and Login require `X-Auth-Token` header.

## Configuration

Configuration file: `etc/config.yaml`

```yaml
version: 1.0.0
kind: GoRedfishServer

server:
  host: 0.0.0.0
  port: 8443

admin:
  username: admin
  password: "Passw0rd!"
  role: Administrator

sensor:
  interval_seconds: 5
  temperature_fluctuation: 2.0
  fan_fluctuation: 200.0

session:
  timeout_seconds: 3600

account:
  min_password_length: 8
  max_password_length: 20

bmc:
  uuid: "a1b2c3d4-e5f6-7890-abcd-ef1234567890"
  firmware_version: "1.0.0"
  model: GoRedfishServer
```

Configuration is loaded via [Viper](https://github.com/spf13/viper) following the pegasusiam pattern. Defaults are defined in `configs/default.go` and can be overridden by the YAML file.

## Project Structure

```
go-redfish-server/
├── main.go                  # Entry point + Swagger annotations
├── cmd/                     # CLI commands (cobra)
│   ├── root.go              #   Root command + config loading
│   ├── serve.go             #   Start HTTP server
│   └── version.go           #   Print version
├── configs/                 # Viper default values
├── constants/               # Application constants
├── controller/api/          # HTTP handlers (one per file)
├── middleware/              # Auth middleware
├── server/                  # HTTP server lifecycle + router
├── storages/                # In-memory data stores
├── etc/                     # Configuration files
│   └── config.yaml          #   Default YAML config
├── docs/                    # Auto-generated Swagger docs
├── Dockerfile               # Multi-stage Docker build
├── docker-compose.yaml      # Docker Compose setup
└── Makefile                 # Build/run shortcuts
```

## Tech Stack

- **Go 1.22** - Standard library `net/http` (no framework)
- **Cobra** - CLI command management
- **Viper** - Configuration management
- **swaggo/swag** - Swagger/OpenAPI documentation
- **Docker** - Containerized deployment

## License

MIT
