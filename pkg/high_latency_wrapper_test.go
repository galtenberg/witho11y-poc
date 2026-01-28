package witho11y_test

import (
  "context"
  "testing"

  telemeters "witho11y/pkg/telemeters"
  wrappers "witho11y/pkg/wrappers"

  "github.com/stretchr/testify/require"
)

func Test_HighLatencyWrapper_MockReturnsInstantly(t *testing.T) {
  telemeter := telemeters.NewMockTelemeter()

  // Mock the high-latency dependency to return instantly.
  mockSlowCall := func(ctx context.Context, params ...any) (int, string, error) {
    return 504, "timeout", nil
  }

  wrapped := wrappers.BeforeAfterDurationWrapper(
    mockSlowCall,
    telemeter,
    map[string]interface{}{"param.0": nil},
    map[string]interface{}{
      "dependency.name": "ExampleHighLatency",
      "response.code":   "result.0",
    },
  )

  _, err := wrapped(context.Background(), "param1")
  require.NoError(t, err)

  events := telemeter.GetEvents()
  require.Len(t, events, 1)
  require.Equal(t, "ExampleHighLatency", events[0].Fields["dependency.name"])
  require.Equal(t, "param1", events[0].Fields["param.0"])
  require.Equal(t, 504, events[0].Fields["response.code"])
  if duration, ok := events[0].Fields["duration_ms"].(float64); ok {
    require.GreaterOrEqual(t, duration, float64(0))
  } else {
    t.Fatalf("expected duration_ms to be float64, got %T", events[0].Fields["duration_ms"])
  }
}
