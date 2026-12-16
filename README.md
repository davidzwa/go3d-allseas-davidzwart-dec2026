# Go3D

Go3D is an application written for the AllSeas coding assignment. This is a application is written from scratch with Domain-Driven-Design in mind.
This app is a fictive 3D Printer manager backend, which mimics existing applications like OctoPrint, Moonraker/Klipper or PrusaLink. No prior knowledge is assumed.

> **Background**: I'm an active contributor to the open-source project FDM Monster (I created this project in ~2021). That project is a very mature NodeJS & Vue project with documentation.
> Although FDM Monster could have been used in this interview assignment, I chose to implement a simpler newer project in Go instead. My reasoning is that this makes review easier, allows for much smaller scope, allows me to show edge-development and, finally, it simply shows a more recent project. Still, read on to see how we are going to integrate with FDM Monster.
> Enjoy!

## Problem description

It is not always easy to print on a 3D Printer. If a 3D printer does not have a premade app to upload a 3D Print file, you're presented with a choice: either I walk to the device with a USB stick/SD Card to print the file, or you build your own app to interact with it over the network. Especially for professionals who have so-called 3D Print Farms (100's of printers), walking to the printer physically is not achievable.

Fictive scenario: for these print-farm people it would be very nice if a virtual printer app existed.

Our problem here is: how can we virtualize/simulate a 3d printer in a simple Go backend?

### Solution

Go3D is a simple, fictive Go backend meant to show how simple it can be to interpret and simulate a 3D Printer. In a real situation, such an app would instruct the 3D Printer hardware using serial (over USB) or using ethernet. In other fictive situations 3d printers are simulated (both OctoPrint and Moonraker have solutions for this).

## App features

The app has these features:

- [x] It provides an API to upload a print (`.gcode` files only; extension is case-insensitive)
- [x] It protects the printer from starting two prints at a time
- [x] It allows starting, canceling, pausing and resuming a print assigned to the one printer it is connected to
- [x] It tracks the printer temperature, active print file, print progress, and printer state
- [x] Printer status updates are shared over NATS

Furthermore these elements are important for the simulator:

- [x] It processes GCODE and runs it at much high speed (see section [_GCODE protocol_](#gcode-protocol) for more info)
- [x] It accounts for some thermal inertia of the 3D printer's heated nozzle and heated bed.

### App MVP and stretch goals

The core of the app can be marked completed when these goals are reached:

- [x] The app starts without compilation errors.
- [x] The Go3D app checks off all app features specified above.
- [x] The Go3D app can be connected to in a custom build of FDM Monster, and 3d prints can be started and completed there.
- [x] The app has unit tests covering the internal services and domain model.
- [x] The app has integration tests covering the API.
- [x] docker-compose.yml is provided with fdm-monster, go3d and sqlite database

#### Stretch goals

- [x] The app uses NATS to convey printer and print status reports on an interval to FDM Monster.
- [ ] The app requires an API key to be configured in FDM Monster over the API as well as NATS.

## Getting started

1) Please ensure docker is installed and running .
2) Run `docker compose up -d`
3) Ensure `nats`, `go3d-api`, `nats-listener`, `fdm-monster` and `fdm-monster-client` are running
4) Open `http://localhost:3000/printer-grid` in your browser.
5) Observe that you are viewing the FDM Monster printer grid
6) Observe that you are able to see  the `Go3D Printer (1)` instance and it's stated as "OPERATIONAL".
7) Run `docker logs -f nats-listener` and observe you can inspect the print status events. Keep this shell open.
8) EITHER Drag and drop the `scripts\sample-25mm_0.4n_0.2mm_PLA_MK4ISMMU3_5h59m.gcode` file onto the printer tile.
9) OR run `cd scripts; ./upload.ps1` or `cd scripts; bash ./upload.sh` (sudo might be required depending on your docker group configuration)
10) Observe that the printer is marked as "PRINTING" and the file is progressing.
11) Revisit the output of `nats-listener` and see how the print file and progress have changed over time and the print has eventually completed.

### Evaluation and improvements

This app is quite simple and it has nearly 0 dependencies. This makes it less overloading to review.

It can be improved in the following ways:

- Add a http router library with standard middleware.
- Better observability with structured logging and tracing (grafana/otel-contrib).
- Core NATS approach is not durable meaning events can be dropped. Handle NATS failures/disconnects gracefully.
- API hardening is missing
  - Add an authentication/RBAC/FGA layer (feature not ticked off in stretch goals).
  - Add CORS
  - Add DDoS protection (max request size)
  - Clean up uploaded & unused print files
- No Swagger/OpenAPI is added.
- Reduce the event-distribution plumbing.
- No GitHub Actions CI/CD is added.
- Clean shutdown procedure is missing.
- Better file storage implementation:
  - Database for indexing files
  - Storage service to manage files
- Implement a PrintJob domain model to separate printer from print status.
  - This unlocks adding the Print History feature.

### Running tests

All tests `go test ./...`

Code coverage `powershell -File scripts/coverage.ps1` (Windows) or
`sh scripts/coverage.sh` (Unix-like). This creates `coverage.html` and
`coverage.out`.

Integration tests `go test -tags=integration ./test/integration`

E2E test `go test -tags=e2e ./test/e2e`

### Documentation

- [_Architecture and flow_](./docs/ARCHITECTURE.md)
- [_Scripts_](./scripts/README.md)
- [_TODO_](./TODO.md)
- [_FDM Monster sqlite (seed)_](./.fdm-monster/database/README.md)
- `docker-compose.yml`

## GCODE protocol

_This is optional background knowledge!_

3D Printer most often run on the GCODE protocol. This is a industry wide automated manufacturing protocol which captures instructions for the printer. The GCODE protocol is often be captured in a `.gcode` file. This human-readable file is roughly structured like so:

- prefix comment block
- layers block (with comment lines in between)
- end comment block

The following simplified `.gcode` file shows how an example gcode file can be produced. It is out of scope to understand how this is done with slicer software. All you need to know is this:

- Comments lines are prefixed with `;`
- Layers are represented with `;LAYER_CHANGE` comments
- Both at the start and end metadata can be expected. Try to find `estimated printing time (normal mode) = ...`

```gcode
; generated by PrusaSlicer 2.9.7 on 2026-12-14 at 17:43:37 UTC

; === PREAMBLE ===
M73 P0 R359
M201 X4000 Y4000 Z200 E2500

; === LAYER ===
;LAYER_CHANGE
;Z:0.2
;HEIGHT:0.2
;TYPE:Perimeter
;WIDTH:0.499999
G1 X118.084 Y127.88 F18000

; === END ===
M104 S0
M140 S0
M107
M84 X Y E

; max_layer_z = 90
; filament used [mm] = 60665.91
; filament used [g] = 180.94
; total filament used [g] = 180.94
; estimated printing time (normal mode) = 5h 59m 27s
; prusaslicer_config = end
```

The keen reader is invited to study <https://marlinfw.org/docs/gcode/> for more information how the common Marlin GCODE spec works.
This is the most commonly used protocol specification for GCODE used by 3D Printers.
