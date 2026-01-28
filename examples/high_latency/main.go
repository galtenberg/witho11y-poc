package main

import (
  "context"
  "fmt"
  "time"

  witho11y "witho11y/pkg"
  telemeters "witho11y/pkg/telemeters"
  wrappers "witho11y/pkg/wrappers"
)

func ExampleHighLatency(ctx context.Context, sleep time.Duration, params ...any) (int, string, error) {
  time.Sleep(sleep)
  return 404, "try again", nil
}

func ObserveHighLatency(sleep time.Duration, call func(context.Context, time.Duration, ...any) (int, string, error), telemeter witho11y.Telemeter) witho11y.Telemeter {
  if call == nil {
    call = ExampleHighLatency
  }
  if sleep == 0 {
    sleep = 3 * time.Second
  }
  if telemeter == nil {
    telemeter = telemeters.NewOTelTraceWrapper()
  }
  wrappedFunc := wrappers.BeforeAfterDurationWrapper(
    call,
    telemeter,
    map[string]interface{}{"param.0": nil},
    map[string]interface{}{"dependency.name": "ExampleHighLatency", "response.code": "result.0"},
  )
  results, _ := wrappedFunc(context.Background(), sleep, "param1", 99)
  fmt.Println(results[1].(string))
  return telemeter
}

func main() {
  ObserveHighLatency(3*time.Second, nil, nil)
}
