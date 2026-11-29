# My-RPC

A from-scratch Remote Procedure Call (RPC) framework implemented in Go.

The goal of this project is to build an RPC framework layer by layer, starting with the transport layer and gradually adding message framing, serialization, service registration, request dispatching, and client/server abstractions. Each component is implemented from first principles to understand how production RPC systems are designed.

---

## Current Features

The project currently provides a reusable TCP transport layer with the following capabilities:

- TCP server implementation
- Centralized TCP server configuration through a Config structure
- Concurrent connection handling (goroutine per connection)
- Pluggable connection handlers
- Echo handler for transport validation
- Structured logging using Go's `log/slog`
- Per-connection logging with unique connection IDs
- Graceful server shutdown using `context.Context`
- Signal-based shutdown (`SIGINT`/`SIGTERM`)
- Active connection tracking using `sync.WaitGroup`
- Graceful draining of in-flight connections during shutdown
- Configurable shutdown timeout to prevent indefinite blocking
- Configurable per-connection read timeouts
- Configurable per-connection write timeouts
- Automatic deadline refresh before every read/write operation
- Graceful handling of idle and stalled client connections
- Concurrent TCP load-test client
- 1000 concurrent client connections
- Persistent TCP connection testing
- 100 sequential request/response cycles per client
- Response validation for every request
- Synchronization of concurrent clients using `sync.WaitGroup`
- Structured per-message test results
- Per-message latency measurement
- Total test duration measurement
- Throughput measurement in messages per second
- Average latency calculation
- P50, P95, P99, and maximum latency calculation
- Client-side connection timeout using `net.DialTimeout`
- Client-side I/O deadlines to prevent load tests from hanging indefinitely
- Length-prefix frame encoder using a 4-byte big-endian payload length
- Configurable protocol constant for the 16 MiB maximum payload size
- Payload size validation before writing
- Complete frame writes with partial-write handling
- Propagation of writer errors during frame encoding
- Unit tests for normal, empty, binary, oversized payloads, partial writes, writer failures, and maximum-size payloads
- Length-prefix frame decoder using `ReadFrame(io.Reader) ([]byte, error)`
- Complete header and payload reads using `io.ReadFull`
- Payload length validation before memory allocation
- Handling of truncated headers and payloads
- Support for empty and binary payloads during frame decoding
- Unit tests for valid frames, partial reads across multiple Read calls, truncated length headers and payloads, oversized declared lengths, and     malformed-input error handling
- Framed echo handler using `ReadFrame` and `WriteFrame`
- Length-prefixed request and response messages over persistent TCP connections
- Support for arbitrary binary payloads in the echo handler
- Load-test client using framed requests and responses
- Integration tests for binary payloads and multiple frames per connection
- Go fuzz testing for `ReadFrame` using arbitrary byte sequences
- Fuzz validation of malformed headers, oversized lengths,
  truncated payloads, and successful payload decoding
- Benchmarks for `WriteFrame` and `ReadFrame` using Go's testing package
- Benchmark allocation reporting with `-benchmem`
- Reflection-based RPC service registration
- Service name validation and duplicate registration prevention
- Nil receiver validation, including typed-nil receivers
- Automatic enumeration of exported service methods
- Reflection-based method signature validation
- Filtering of variadic and incompatible methods
- Extraction of method argument and response types
- Storage of registered methods in a service registry
- Thread-safe service registration using `sync.RWMutex`
- Integration of the JSON RPC protocol with the TCP connection handler
- Server-side RPC request processing over persistent TCP connections
- Reading and decoding framed RPC requests
- Validation of incoming RPC requests and method names
- Service and method resolution through the reflection-based registry
- Dynamic decoding of method arguments using registered argument types
- Reflection-based service method invocation using `reflect.Value.Call`
- Handling of service method execution errors and panics
- Construction of successful and structured error responses
- JSON serialization and framed transmission of RPC responses
- Error handling for malformed requests, unknown methods, invalid arguments, and response serialization failures
- Client-side RPC abstraction through a simple `Call(method, args, reply)` interface.
- TCP connection establishment using context-aware dialing.
- RPC request construction with unique request identifiers.
- JSON serialization of RPC arguments and request messages.
- Length-prefixed request transmission using the framing layer.
- Reading and decoding framed RPC responses.
- Response validation and request-response ID matching.
- Deserialization of RPC results into caller-provided reply values.
- Propagation of structured remote RPC errors to the caller.
- Connection lifecycle management with safe, idempotent closing.
- Serialized request/response operations over a persistent TCP connection.
- End-to-end RPC integration tests using a real TCP connection.
- Calculator service registered with the RPC server for integration testing.
- Integration tests for Add, Subtract, Multiply, and Divide operations.
- Verification of successful RPC request-response cycles.
- Division-by-zero error propagation from server to client.
- Unknown service and method error handling.
- Verification that the persistent connection remains usable after RPC-level errors.
- Integration-test server setup using an automatically assigned TCP port.
- TCP server support for externally supplied listeners through `Serve(ctx, listener)`.

At this stage, the project includes a reusable TCP transport layer, a length-prefixed framing protocol, and an independent JSON-based RPC message protocol.

The JSON protocol defines request and response structures, request identifiers, method names, parameters, success results, and structured errors. It includes JSON encoding, decoding, message validation, and unit tests for valid messages and malformed inputs.

The framing layer remains responsible for message boundaries, while the protocol layer defines the structure and semantics of RPC messages.

The project now includes a reflection-based RPC service registration layer.

The server can register service receivers, inspect their exported methods using Go reflection, validate method signatures, extract argument and response types, and store eligible methods in a service registry for later request dispatching.

The project now integrates the JSON-based RPC protocol with the TCP transport layer.

The RPC server supports end-to-end server-side request processing, including framed request reading, JSON decoding, service and method resolution, reflection-based method invocation, response serialization, and framed response transmission.

The service registry and request dispatcher work together to dynamically invoke registered service methods based on incoming RPC requests.
The project now includes a client-side RPC abstraction. Applications can establish a TCP connection to an RPC server and invoke registered service methods through a simple `Call(method, args, reply)` interface.

The client handles request serialization, framed network communication, response decoding, request-response correlation, result deserialization, and remote error propagation.

Together, the RPC client and server provide the core request-response communication flow of the framework over persistent TCP connections.


---

## Project Structure

```text
.
├── cmd
│   ├── server
│   │   └── main.go
│   │
│   └── loadtest
│       ├── main.go
│       ├── client.go
│       ├── metrics.go
│       └── report.go
├── docs
│   └── framing
│       └── README.md
├── internal
│   ├── framing
│   │   ├── frame.go
│   │   ├── frame_test.go
│   │   └── frame_bench_test.go
│   ├── client
│   │   ├── client.go
│   │   ├── client_test.go
│   │   ├── calculator_test.go
│   │   └── integration_test.go
|   ├── protocol
|   │   ├── message.go
|   │   ├── message_test.go
|   │   └── errors.go
│   ├── rpcserver
│   │   ├── registry.go
│   │   └── registry_test.go
│   │   └── server.go
│   │   └── server_test.go
│   ├── logger
│   │   └── logger.go
│   └── transport
│       └── tcp
│           ├── handler.go
│           ├── echo_handler.go
│           ├── timeout_conn.go
│           └── server.go
├── go.mod
└── README.md
```

### `cmd/server`

Application entry point.

Responsible for:

- Creating the application logger
- Creating the TCP server configuration
- Initializing the TCP server
- Wiring dependencies
- Creating the root application context
- Handling operating system shutdown signals (`SIGINT`/`SIGTERM`)
- Starting the server

## Server Configuration

TCP server configuration is encapsulated in a `Config` structure.
### `cmd/loadtest`

The load-test client is split into focused components:

- `main.go` — orchestrates concurrent clients and result collection
- `client.go` — manages TCP connections, request/response validation, and per-message results
- `metrics.go` — calculates throughput and latency statistics
- `report.go` — formats and prints load-test results

```go
type Config struct {
    Address         string
    ReadTimeout     time.Duration
    WriteTimeout    time.Duration
    ShutdownTimeout time.Duration
}
### `internal/framing`

Implements the message framing layer independently of the TCP transport.

Current responsibilities:

- Encoding payload lengths as unsigned 32-bit big-endian integers
- Writing length-prefixed frames using `WriteFrame(io.Writer, []byte) error`
- Reading length-prefixed frames using `ReadFrame(io.Reader) ([]byte, error)`
- Enforcing the maximum payload size of 16 MiB during encoding and decoding
- Handling partial writes using a full-write helper
- Handling partial header and payload reads using `io.ReadFull`
- Validating payload lengths before memory allocation
- Propagating contextual errors for header and payload I/O failures
- Unit testing valid frames, empty and binary payloads, partial reads, truncated headers and payloads, oversized declared lengths, and malformed-input handling
- Processing length-prefixed frames through the pluggable handler
- Keeping framing and message-processing logic outside the TCP server lifecycle implementation
- Fuzz testing `ReadFrame` against arbitrary and malformed byte sequences
  to validate decoder robustness and payload correctness
- Benchmarking frame encoding and decoding across different payload sizes
- Measuring execution time and memory allocations with Go benchmarks

The framing package does not manage connections, deadlines, or connection lifecycle.


### `internal/logger`

Provides the application's structured logging configuration.

Uses Go's standard `log/slog` package and exposes a single logger that is injected into the server. The server creates child loggers for each accepted connection, automatically attaching contextual information such as:

- Connection ID
- Remote client address

This keeps logging consistent while avoiding repeated log fields throughout the codebase.

### `internal/transport/tcp`

Implements the networking layer.

The transport layer is intentionally independent of any RPC-specific logic.

Responsibilities include:

- Listening on a TCP address
- Accepting incoming connections
- Assigning unique connection IDs
- Creating connection-scoped loggers
- Spawning a goroutine for every client
- Delegating connection processing to a handler
- Tracking active client connections
- Reacting to context cancellation
- Stopping acceptance of new connections during shutdown
- Waiting for active connections to complete
- Forcing shutdown after a configurable timeout
- Applying configurable read/write deadlines to every connection
- Detecting idle or stalled clients through connection deadlines
- Enforcing connection-level timeout policies independently of protocol logic
- Supporting externally supplied TCP listeners through `Serve(ctx, listener)`.
- Allowing callers to control listener creation and retrieve the actual bound address.
- Supporting integration tests with dynamically assigned local TCP ports.

---
### `internal/protocol`

Implements the JSON-based RPC message protocol independently of the transport and framing layers.

Current responsibilities:

- Defining RPC request structures with JSON tags.
- Defining RPC response structures for successful and failed calls.
- Representing request identifiers using unsigned 64-bit integers.
- Representing fully qualified method names using the `Service.Method` format.
- Using `json.RawMessage` for method parameters and response results to support different argument and return types.
- Defining structured RPC errors with numeric error codes and descriptive messages.
- Encoding RPC requests and responses into JSON.
- Decoding incoming JSON requests into typed request structures.
- Validating request method names, parameters, and response invariants.
- Ensuring responses contain either a result or an error, but not both.
- Providing helpers for constructing successful and error responses.
- Unit testing JSON serialization, deserialization, validation, and malformed messages.

The protocol package does not manage TCP connections, message framing, or service method execution.

It operates on JSON payloads and remains independent of the transport layer and framing implementation.
## JSON RPC Wire Protocol

The RPC protocol uses JSON to represent requests and responses. Each JSON message is transported as a length-prefixed frame using the existing framing layer.
### `internal/rpcserver`

Implements the RPC server-side service registration and request-dispatching functionality using Go reflection.

Current responsibilities:

- Registering service receivers using `Register(name string, receiver any)`.
- Validating service names and rejecting empty names or names containing dots.
- Validating receivers and rejecting nil and typed-nil values.
- Enumerating exported service methods using Go reflection.
- Validating method signatures and filtering incompatible methods.
- Extracting and storing method argument and response types.
- Maintaining a thread-safe service registry using `sync.RWMutex`.
- Reading framed RPC requests from established TCP connections.
- Decoding and validating incoming JSON RPC requests.
- Extracting service and method names from fully qualified method names (`Service.Method`).
- Looking up registered services and methods.
- Decoding request parameters into the registered method's argument type.
- Dynamically invoking registered methods using `reflect.Value.Call`.
- Handling method execution errors and recovering from method panics.
- Constructing successful and structured error responses.
- Encoding responses into JSON and writing them as length-prefixed frames.
- Handling request-processing errors without exposing internal implementation details to clients.

The RPC server implements the TCP transport's `Handler` interface. This allows the TCP transport to delegate accepted connections to the RPC server without depending on RPC-specific functionality.

The RPC server processes requests over established connections, while the TCP transport remains responsible for connection acceptance, timeouts, concurrency, and lifecycle management.

### Request Format

Every RPC request contains:

- `id`: Unique request identifier used to correlate responses.
- `method`: Fully qualified method name in the `Service.Method` format.
- `params`: JSON object containing method arguments.

Example:

```json
{
  "id": 1,
  "method": "Calculator.Add",
  "params": {
    "a": 2,
    "b": 3
  }
}
```

### Successful Response

A successful response echoes the request identifier and contains the method result.

```json
{
  "id": 1,
  "result": 5
}
```

### Error Response

A failed request returns a structured error containing a numeric code and descriptive message.

```json
{
  "id": 1,
  "error": {
    "code": 404,
    "message": "method not found"
  }
}
```

### Initial Error Codes

| Code | Meaning |
| --- | --- |
| 400 | Invalid request |
| 404 | Method not found |
| 500 | Internal server error |

### Protocol Design

- Request identifiers allow clients to correlate responses with their original requests.
- `json.RawMessage` keeps method parameters and results independent of specific Go types.
- Request and response validation enforces protocol-level invariants.
- Successful responses contain a result, while failed responses contain a structured error.
- JSON serialization is kept separate from message framing and TCP transport.

The protocol package currently defines and validates these messages independently. 
### RPC Request Processing

The RPC server processes incoming requests using the existing framing, protocol, and service registry components.

Each accepted TCP connection is delegated to the RPC server through the `tcp.Handler` interface.

The request-processing lifecycle consists of the following steps:

1. **Read Request Frame:** Read the incoming length-prefixed frame using `framing.ReadFrame`.
2. **Decode Request:** Deserialize the JSON payload into a `protocol.Request` using `protocol.DecodeRequest`.
3. **Resolve Method:** Extract the service and method names from the fully qualified method name (`Service.Method`).
4. **Method Lookup:** Search the registered service registry for the requested service and method.
5. **Decode Arguments:** Deserialize the request parameters into the argument type stored during service registration.
6. **Invoke Method:** Dynamically invoke the registered service method using `reflect.Value.Call`.
7. **Handle Execution Result:** Process the method's return value, handle returned errors, and recover from unexpected method panics.
8. **Construct Response:** Create either a successful RPC response or a structured error response.
9. **Encode Response:** Serialize the response into JSON.
10. **Write Response Frame:** Send the encoded response using `framing.WriteFrame`.
### `internal/client`

Implements the client-side RPC abstraction, allowing applications to invoke remote service methods without directly handling TCP connections, message framing, or JSON serialization.

Current responsibilities:

- Establishing TCP connections to RPC servers.
- Managing the underlying network connection.
- Generating unique request identifiers.
- Constructing and validating RPC requests.
- Serializing method arguments into JSON.
- Writing length-prefixed RPC request frames.
- Reading length-prefixed response frames.
- Decoding and validating RPC responses.
- Verifying response identifiers against their corresponding requests.
- Deserializing successful results into caller-provided reply values.
- Returning structured remote RPC errors.
- Serializing request/response operations over a connection.
- Providing safe and idempotent connection closing.

The client uses the existing framing and protocol packages rather than implementing separate message encoding or transport logic.

The client is responsible for initiating RPC calls and interpreting responses, while the RPC server remains responsible for service lookup, argument decoding, and method invocation.
### RPC Client Call Lifecycle

The client exposes a simple method invocation interface:

```go
Call(method string, args, reply interface{}) error
```

A client call follows these steps:

1. **Generate Request ID:** Generate a unique identifier for the RPC call.
2. **Construct Request:** Create a `protocol.Request` containing the request ID, fully qualified method name, and arguments.
3. **Encode Request:** Serialize the request into JSON using the protocol package.
4. **Write Request Frame:** Send the encoded request using `framing.WriteFrame`.
5. **Read Response Frame:** Wait for the corresponding response using `framing.ReadFrame`.
6. **Decode Response:** Deserialize the JSON payload into a `protocol.Response`.
7. **Validate Response:** Validate the response structure and verify that its ID matches the original request.
8. **Handle Result:** Return a remote RPC error if the response contains an error; otherwise, deserialize the result into the caller-provided reply value.

The client and server communicate through the same framing and JSON protocol implementations. The client does not execute server-side request processing; it only sends requests and interprets responses.

### Error Handling

The server handles errors at each stage of request processing.

| Error scenario | RPC error code |
| --- | --- |
| Invalid or malformed request | 400 |
| Unknown service or method | 404 |
| Invalid method arguments | 400 |
| Service method execution failure | 500 |
| Method panic | 500 |
| Response serialization failure | 500 |

Transport-level failures, such as incomplete frames or failed network writes, terminate the affected connection rather than being treated as application-level RPC errors.

The server uses structured logging to record processing failures while returning controlled error messages to clients.
## Architecture
text
```

                              Application
                                   |
                                   |
                        signal.NotifyContext()
                                   |
                                   v
                            context.Context
                                   |
                                   v
                         +-------------------+
                         |     TCP Server    |
                         +-------------------+
                                   |
                +------------------+----------------------+
                |                                         |
                v                                         v
       Accept TCP Connections                      Wait for Context
                |                                         |
                v                                         v
       Generate Connection ID                      Shutdown Signal
                |                                         |
                v                                         v
       Create Child Logger                            listener.Close()
                |                                         |
                v                                         v
       Wrap Connection with                      Stop Accepting New Clients
           TimeoutConn                                     |
                |                                          v
                v                               Wait for Active Connections
        WaitGroup.Add(1)                                    |
                |                                +---------+----------+
                v                                |                    |
         Handler Interface                       v                    v
                |                         All Connections       Shutdown Timeout
                v                                Done                  |
         +----------------+                       |                    |
         |  RPC Server    |                       +---------+----------+
         +----------------+                                 |
                |                                           v
                |                                      Server Exit
                |
                v
         +------------------+
         |   Handle(conn)   |
         +------------------+
                |
                v
          Read Request Frame
                |
                v
         framing.ReadFrame()
                |
                v
       +----------------------+
       |   JSON RPC Request   |
       +----------------------+
                |
                v
       protocol.DecodeRequest()
                |
                v
       Validate Request Fields
                |
                v
       Extract Service.Method
                |
                v
       +----------------------+
       |   Service Registry   |
       +----------------------+
                |
                v
          Lookup Service
                |
                v
          Lookup Method
                |
                +------------------------+
                |                        |
                v                        v
          Method Found             Method Not Found
                |                        |
                v                        v
       Decode Method Arguments    Create 404 Error Response
                |
                v
       +------------------------+
       |   Method Metadata      |
       |------------------------|
       | reflect.Value          |
       | Argument Type          |
       | Reply Type             |
       +------------------------+
                |
                v
       Invoke Registered Method
                |
                v
        reflect.Value.Call()
                |
                +------------------------+
                |                        |
                v                        v
         Method Successful          Method Error/Panic
                |                        |
                v                        v
       Create Result Response     Create 500 Error Response
                |                        |
                +-----------+------------+
                            |
                            v
                  +-------------------+
                  |  RPC Response     |
                  +-------------------+
                            |
                            v
                 protocol.EncodeResponse()
                            |
                            v
                   framing.WriteFrame()
                            |
                            v
                    Write to TCP Client
                            |
                            v
                   Response Sent
                            |
                            v
                 Read Next Request Frame
                            |
                            |
                       (Request Loop)


       CONNECTION TIMEOUT MANAGEMENT
       =============================

                 TimeoutConn
                     |
           +---------+---------+
           |                   |
           v                   v
        Read()              Write()
           |                   |
           v                   v
    SetReadDeadline     SetWriteDeadline
           |                   |
           +---------+---------+
                     |
                     v
              Underlying net.Conn
                     |
                     v
              Timeout / I/O Error
                     |
                     v
            Handler Exits on Error
                     |
                     v
            Connection Closed by
              TCP Server Lifecycle
```

The transport layer manages networking concerns only.

Application behavior is delegated through the `Handler` interface, allowing different protocols to be implemented without modifying the transport layer.

---
### RPC Service Registration

The RPC server maintains a service registry containing registered service names and their eligible methods.

During registration, Go reflection is used to inspect service receivers, enumerate exported methods, validate method signatures, and store method metadata.


## Handler Abstraction

The transport layer communicates only through the following interface:

```go
type Handler interface {
    Handle(net.Conn, *slog.Logger)
}
```

Every accepted connection receives:

- The network connection
- A connection-scoped logger

This keeps the transport layer reusable while enabling handlers to produce structured logs without knowing how logging is configured.

The echo handler uses the framing package to read complete messages with
`ReadFrame` and write responses with `WriteFrame`. It supports multiple
frames on a single connection and echoes payload bytes without interpreting
them as text.

The transport layer continues to own connection lifecycle management,
while the handler owns echo behavior.

---

## Structured Logging

Logging is implemented using Go's standard `log/slog` package.

A single application logger is created during startup and injected into the TCP server.

For every accepted connection, the server creates a child logger containing connection-specific context.

Example log output:

```text
time=2026-07-06T12:30:11Z
level=INFO
msg="connection accepted"
conn_id=3
remote_addr=127.0.0.1:51243
```

This design allows future RPC request logs to automatically include additional context such as request IDs, service names, and method names.

---

## Running

Start the server:

```bash
go run ./cmd/server
```

The server listens on:

```text
:8080
```

---

## Testing

Using `netcat`:

### Manual Framed Echo Test

Start the server:

```bash
go run ./cmd/server
```

Send a length-prefixed message using netcat:

```bash
printf '\x00\x00\x00\x05hello' | nc -N localhost 8080 | xxd
```

Expected output:

```text
00000000: 0000 0005 6865 6c6c 6f
```

The first four bytes encode the payload length as a big-endian unsigned
integer. The remaining bytes contain the echoed payload.

Test binary data:

```bash
printf '\x00\x00\x00\x04\x00\xFF\x01\xFE' | nc -N localhost 8080 | xxd
```

Test multiple frames on one connection:

```bash
printf '\x00\x00\x00\x05hello\x00\x00\x00\x03rpc' | nc -N localhost 8080 | xxd
```

`nc -N` is supported by OpenBSD netcat. Depending on your installed
netcat implementation, you may need to use `nc -q 0` instead.


The echo handler reads and writes length-prefixed frames. Each request is
decoded into a payload and echoed back in a response frame. Arbitrary binary
payloads and multiple frames over a persistent TCP connection are supported.

### Framing Unit Tests

Run the framing package tests:

```bash
go test ./internal/framing
---
### Scenario-Based TCP Load Test

The load-test command runs an end-to-end scenario against a server process
that it starts automatically. Each scenario opens up to 1000 concurrent
persistent TCP connections, sends length-prefixed request frames, reads
length-prefixed response frames, validates echoed payloads, records
per-message latency, and prints aggregate metrics.

Run the default scenario:

```bash
go run ./cmd/loadtest
```

Select a scenario with the `--scenario` flag:

```bash
go run ./cmd/loadtest --scenario=normal
go run ./cmd/loadtest --scenario=before-start
go run ./cmd/loadtest --scenario=halfway
go run ./cmd/loadtest --scenario=mostly-done
go run ./cmd/loadtest --scenario=idle
```

Available scenarios:

| Scenario | Behavior |
| --- | --- |
| `normal` | Every client sends and validates all 100 messages, then the test completes normally. |
| `before-start` | All clients connect first; the server is shut down before message processing begins. |
| `halfway` | The server is shut down after every client reaches message 50. |
| `mostly-done` | The server is shut down after every client reaches message 90. |
| `idle` | 1000 idle connections are opened, held briefly, and then the server is shut down. |

The normal, halfway, and mostly-done scenarios perform 100 sequential
request/response cycles per client. With the default 1000 clients, that is up
to 100,000 writes, reads, and response validations. The client uses a 5-second
connection and per-request I/O timeout.

Each completed run reports:

- Connections
- Total messages
- Successful and failed messages
- Duration
- Message throughput
- Average latency
- P50, P95, and P99 latency
- Maximum latency
- Server shutdown errors, when applicable

Example report:

```text
Load Test Results
=================
Connections:       1000
Messages:          100000
Successful:        100000
Failed:            0

Duration:          2.41s
Throughput:        41493.78 msg/s

Average latency:   1.82ms
P50:               1.51ms
P95:               3.20ms
P99:               7.42ms
Max:               15.31ms
```

The scenario runner is intended for local transport and graceful-shutdown
validation. Run one scenario at a time because each run starts a server on
`localhost:8080` and manages its shutdown lifecycle.

This ensures that a stalled server or connection causes the test to fail
instead of hanging indefinitely.
Each request/response cycle also refreshes the connection deadline using
`conn.SetDeadline`, ensuring that individual network operations cannot block
indefinitely.

The deadline is refreshed before every message, so the 5-second timeout
applies independently to each request/response cycle.

Run the load test with:

```bash
go run ./cmd/loadtest

The command prints total messages, successes, failures, duration, throughput,
average latency, and P50/P95/P99/max latency. It exits with a non-zero status
when any message fails, which makes it suitable for CI or a repeatable local
performance check.


---

### Framing Fuzz Tests

The framing package includes Go fuzz tests for `ReadFrame` to validate
decoder robustness against arbitrary byte sequences and malformed input.

The fuzz test checks:

- Incomplete length headers
- Oversized declared payload lengths
- Truncated payloads
- Correct decoding of valid frames
- Preservation of arbitrary binary payloads
- Error handling for malformed input

Run the fuzz test:

```bash
go test -fuzz=FuzzReadFrame -fuzztime=5m ./internal/framing
```
### Protocol Unit Tests

The protocol package includes unit tests for JSON request and response serialization, deserialization, and validation.

The tests cover:

- Decoding valid RPC requests.
- Encoding RPC requests.
- Creating and encoding successful responses.
- Creating and encoding structured error responses.
- Validating request method names and parameters.
- Rejecting missing request identifiers.
- Rejecting invalid JSON parameters.
- Ensuring successful responses do not omit zero-valued results.
- Ensuring responses contain exactly one of `result` or `error`.
- Handling `nil` results as JSON `null`.

Run the protocol package tests:

```bash
go test ./internal/protocol
```

Run all project tests:

```bash
go test ./...
```

Run tests with the race detector:

```bash
go test -race ./...
```
### RPC Client-Server Integration Tests

The RPC client and server are tested together using a real TCP connection.

The integration tests define a Calculator service with four methods:

| Method | Operation |
|---|---|
| `Add` | Adds two integers |
| `Subtract` | Subtracts the second integer from the first |
| `Multiply` | Multiplies two integers |
| `Divide` | Divides the first integer by the second |

The test setup:

1. Creates an RPC server.
2. Registers the Calculator service.
3. Creates a TCP listener on an automatically assigned local port.
4. Starts the TCP server using the externally supplied listener.
5. Establishes an RPC client connection.
6. Executes RPC calls and validates their responses.

The integration tests cover:

- Successful Add, Subtract, Multiply, and Divide calls.
- Division-by-zero error propagation.
- Unknown service handling.
- Unknown method handling.
- Successful RPC calls after previous RPC-level errors.
- Multiple sequential requests over a persistent TCP connection.
- Client and server cleanup after test execution.

Run the RPC client and server integration tests:

```bash
go test -v ./internal/client
```

Run all Calculator integration tests:

```bash
go test -v ./internal/client -run TestCalculator
```

Go automatically mutates seed inputs to explore additional input combinations.
Failing inputs are saved in the fuzz corpus for reproducibility and regression testing.

### Framing Benchmarks

The framing package includes benchmarks for `WriteFrame` and `ReadFrame` across
empty, small (64 B), medium (1 KB), and large (64 KB) payloads.

The benchmarks report execution time, throughput, bytes allocated per operation,
and allocations per operation. The read benchmark prepares the encoded frame
outside the timed section so it measures decoding rather than frame setup.

Run all framing benchmarks with allocation statistics:

```bash
go test -run=^$ -bench=. -benchmem ./internal/framing

## Documentation

- [Length-Prefix Framing Protocol — Design](docs/framing/README.md)

The framing documentation defines the four-byte big-endian length prefix,
the 16 MiB maximum payload, zero-length payload behavior, oversized-frame
rejection, and partial-read handling.

The `WriteFrame` encoder and `ReadFrame` decoder have been implemented and
integrated with the framed echo handler. End-to-end integration tests and
load-test scenarios validate framed request/response communication over TCP.
---
## Design Principles

This project follows a few guiding principles:

- Keep networking independent of protocol implementation.
- Separate application lifecycle management from transport responsibilities.
- Prefer dependency injection over global state.
- Build reusable components with clear responsibilities.
- Use structured logging from the beginning.
- Design components around `context.Context` for cancellation and graceful lifecycle management.
- Gracefully drain in-flight work before process termination.
- Evolve the framework incrementally while maintaining a clean architecture.
- Keep connection-level policies (timeouts, lifecycle management) inside the transport layer.