# Go Redfish Mock Server

A lightweight Redfish API mock server written in Go. Simulates a BMC with real-time sensor data, power state management, session authentication, and SSE.

## Features

- Redfish v1.17.0 compliant (DMTF specification)
- Session-based auth (X-Auth-Token) + Basic Auth
- RBAC: Administrator / Operator / ReadOnly
- Power state machine: On, ForceOff, GracefulShutdown, ForceRestart, PowerCycle
- Live sensor simulation (CPU temp, fan RPM, inlet temp updates every 5s)
- Account CRUD with role-based access control
- Server-Sent Events (SSE) for real-time event streaming
- Zero external dependencies, pure Go 1.22+ standard library
- Docker ready, multi-stage build

## Quick Start

    make run
    # or
    docker compose up --build -d

## Default Credentials

    admin / Passw0rd!  (Administrator role)

## Architecture

    cmd/server/main.go           Entry point + route registration
    internal/
      models/redfish.go          Redfish JSON structs
      store/store.go             In-memory state
      auth/auth.go               Auth middleware + RBAC
      redfish/handlers.go        All endpoint handlers

## License

MIT
