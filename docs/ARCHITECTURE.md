# Architecture

## Overview

Go3D is a Go-based HTTP API and 3D printer simulator. It follows a layered architecture with a clear separation between domain logic, application orchestration, infrastructure and external adapters.

## Project structure

```text
main.go                         Application entry point

adapters/
  http/
    routes.go                   HTTP handlers and routing

bootstrap/
  api/                          Application composition and dependency wiring
  simulator/                    Printer simulation and G-code execution

internal/
  application/
    commands/                   Application use cases
    ports/                      Interfaces for infrastructure dependencies

  domain/
    errors.go                   Domain errors
    printer_status.go           Printer status definitions
    printer.go                  Printer state and business rules
    events/                     Domain event definitions

  infrastructure/
    events/                     Event dispatcher implementation
    messaging/
      nats/                     NATS connection management and publishers
        publisher/              Background service publishing printer state periodically
```

## Architectural responsibilities

### Domain

Owns printer state and business rules.

- Printer lifecycle and status transitions.
- Current print file, progress and current layer.
- No dependencies on HTTP, NATS or infrastructure implementations.

### Application

Coordinates use cases and domain operations.

- Handles commands such as uploading and starting a print.
- Dispatches events after successful operations.
- Depends on application ports rather than infrastructure implementations.

### Adapters

Expose application functionality to external clients.

- HTTP routes and request handlers.
- Translate HTTP requests into application commands.

### Infrastructure

Provides technical implementations of application dependencies.

- Event dispatcher with support for multiple subscribers.
- NATS connection management.
- NATS publishers for printer lifecycle events and periodic status updates.

### Simulator

Simulates printer operation by interpreting G-code.

- Parses G-code files and processes commands.
- Simulates movement and temperature changes.
- Updates printer state through domain methods.
- Supports print cancellation.

## Event flow

Events are dispatched through the event dispatcher. Multiple handlers can subscribe to the same event.

```mermaid
flowchart TD
    A[UploadPrintCommand] --> B[Printer.StartPrint]
    B --> C[Dispatcher.Dispatch: PrintStarted]
    C --> D[Simulator]
    C --> E[PrinterStatusPublisher]
    E --> F[NATS]
```

The NATS publisher translates application and domain events into NATS messages using dedicated subjects.

### NATS event subjects

- `printer.print.started`
- `printer.print.paused`
- `printer.print.resumed`
- `printer.print.completed`
- `printer.print.failed`
- `printer.print.cancelled`

## Printer status publishing

Printer status is published periodically to the `printer.status` NATS subject.

The status payload includes:

- Printer status
- Active print file
- Current layer and total layers
- Print progress
- Nozzle and bed temperatures
- Target temperatures

The printer domain object remains the source of truth. Publishers read its state and expose it to external consumers.

## Runtime and dependencies

- Go HTTP API
- Core NATS for event messaging
- Docker Compose for local service orchestration
- Persistent Docker volume for uploaded print files

The application is composed in the bootstrap layer. Infrastructure implementations are created and injected at startup. Background services are started as part of application initialization and stopped during application shutdown.