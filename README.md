# witho11y

PoC in progress:
1) wraps fragile code with observability
2) provides fast mocks + tests/TDD pattern for fragile code that can’t be called or tested locally
  i) these would be your integration tests, a pattern to follow
  ii) these test your observability, typically something that's not tested

Fragile = could break (due to dependency call, logic failure, out of resources, complexity, other) or could run slow/poorly (high latency, retries, etc), in general would benefit from observability

The core idea is to wrap a function call, record parameters and timing, and send those fields to a pluggable telemetry interface, following OpenTelemetry patterns and API.

In tests, the telemeter is mocked so you can assert on emitted events without invoking the fragile dependency.

## What it does

- Provides a `Telemeter` interface with lifecycle hooks: `Setup`, `AddFields`, and `Finish`
- Wraps functions that accept `context.Context` as the first argument to capture:
  - selected input parameters
  - selected post-call fields (so you control what observability data is emitted)
  - duration (ms) and a success marker
  - error message when the wrapped call returns an error
- Ships telemeter implementations:
  - `OTelTraceWrapper` writes fields as OpenTelemetry span attributes
  - `PrintScreen` logs events to stdout
  - `MockTelemeter` helps test wrapper behavior

## Primary Pattern

Wrap any function call where observability would be useful: fragile dependencies, long‑latency paths (retries/timeouts), or complex logic with nuanced failure modes. Then assert on telemetry in tests.

```go
// Example dependency you don't want to call in tests
func FetchRemote(ctx context.Context, url string) (int, string, error) {
  // pretend this is a long network call...
  return 200, "ok", nil
}

// What you'd actually call to wrap with specified observability
func ObservedFetchRemote() func(context.Context, ...any) ([]any, error) {
  return wrappers.BeforeAfterDurationWrapper(
    FetchRemote,                             // just provide the func name, you'll pass params into this Observed call
    telemeters.NewOTelTraceWrapper(),
    map[string]interface{}{"param.0": nil},  // input params to send to telemetry
    map[string]interface{}{                  // output results to send to telemetry
      "dependency.name": "FetchRemote",
      "response.code":   "result.0",
    },
  )
}
```

Test:
```go
func TestObservedFetch_EmitsTelemetry(t *testing.T) {
  telemeter := telemeters.NewMockTelemeter()
  
  // Test-only stand-in for the real dependency
  FetchRemoteMock := func(ctx context.Context, url string) (int, string, error) {
    return 200, "ok", nil
  }

  // Emulate the Observed call – todo: be able to just use ObservedFetchRemote
  wrappedRemoteCall := wrappers.BeforeAfterDurationWrapper(
    FetchRemoteMock,
    telemeter,
    map[string]interface{}{"param.0": nil},  // input params to send to telemetry
    map[string]interface{}{                  // output results to send to telemetry
      "dependency.name": "remote",
      "response.code":   "result.0",
    },
  )

  _, _ = wrappedRemoteCall(context.Background(), "https://example.com")

  events := telemeter.GetEvents()
  require.Len(t, events, 1)
  require.Equal(t, "remote", events[0].Fields["dependency.name"])
  require.Equal(t, "https://example.com", events[0].Fields["param.0"])
  require.Equal(t, 200, events[0].Fields["response.code"])
}
```

Notes:
- The wrapped function must accept `context.Context` as its first argument
- Return values are collected via reflection; any returned `error` is surfaced
- `beforeFields`/`afterFields` let you filter which fields are recorded, and you can map return values
  by using aliases like `"response.code": "result.0"`

## Clean test environment

To run tests in a clean, predictable environment:

```bash
# from repo root
go clean -testcache
go test ./...
```

If you want to start from a truly fresh module state:
```bash
go clean -modcache
go mod download
go test ./...
```

## Examples

- `examples/unreliable_dependency.go` shows wrapping a function and printing fields
- `examples/high_latency.go` references `WithTraceSpanOtel`, which is not defined in this repo (appears to be a stub or planned API)

Run the example:
```bash
go run examples/unreliable_dependency.go
```

## Repo layout

- `pkg/structs.go` — `Telemeter` interface + event model
- `pkg/wrappers/` — wrappers that add telemetry around calls
- `pkg/telemeters/` — OTel, stdout, and mock telemeters
- `internal/util/` — reflection helpers for calling/collecting results
- `examples/` — usage samples
- `mdcode.go` — helper that prints repo files as Markdown (not part of library API)

## Why this exists

This PoC repo is intentionally small and incomplete. The point is to show a TDD workflow where:
- code wraps fragile dependencies with a telemetry wrapper
- tests use a mock telemeter to verify observability outputs
- the fragile dependency itself is never called in tests (fast, deterministic, local)

If the approach proves useful, it can be expanded into a fuller library or folded into a real service.

## Project notes

- This repo is where the author started learning Golang
- It was originally explored with ChatGPT‑4 and now uses Codex 5.2 to leverage AI pair‑programming
- The implementation favors clarity over performance; there are known overheads (for example, reflection) that are not ideal for production codebases
