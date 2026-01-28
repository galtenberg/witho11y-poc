package main

import (
  "context"
  "testing"
  "time"

  telemeters "witho11y/pkg/telemeters"

  "github.com/stretchr/testify/require"
)

func TestObserveHighLatency_UsesMockAndCapturesTelemetry(t *testing.T) {
  sleep := 250 * time.Millisecond
  mockCall := func(ctx context.Context, sleep time.Duration, params ...any) (int, string, error) {
    return 504, "timeout", nil
  }

  telemeter := telemeters.NewMockTelemeter()
  ObserveHighLatency(sleep, mockCall, telemeter)

  events := telemeter.GetEvents()
  require.Len(t, events, 1)
  require.Equal(t, "ExampleHighLatency", events[0].Fields["dependency.name"])
  require.Equal(t, sleep, events[0].Fields["param.0"])
  require.Equal(t, 504, events[0].Fields["response.code"])
  if duration, ok := events[0].Fields["duration_ms"].(float64); ok {
    require.GreaterOrEqual(t, duration, float64(0))
  } else {
    t.Fatalf("expected duration_ms to be float64, got %T", events[0].Fields["duration_ms"])
  }
}
