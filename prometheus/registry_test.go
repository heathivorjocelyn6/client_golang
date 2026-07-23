package prometheus

import (
	"fmt"
	"sync"
	"testing"
)

type testCollector struct {
	name  string
	value float64
}

func (c *testCollector) Collect() []Metric {
	return []Metric{{Name: c.name, Value: c.value}}
}

func (c *testCollector) Name() string {
	return c.name
}

func TestRegisterAndGather(t *testing.T) {
	r := NewRegistry()
	r.Register(&testCollector{name: "test_metric", value: 42.0})

	metrics, err := r.Gather()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(metrics) != 1 {
		t.Fatalf("expected 1 metric, got %d", len(metrics))
	}
	if metrics[0].Name != "test_metric" || metrics[0].Value != 42.0 {
		t.Fatalf("unexpected metric: %+v", metrics[0])
	}
}

func TestUnregister(t *testing.T) {
	r := NewRegistry()
	r.Register(&testCollector{name: "metric1", value: 1.0})
	r.Register(&testCollector{name: "metric2", value: 2.0})

	r.Unregister("metric1")

	metrics, err := r.Gather()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(metrics) != 1 {
		t.Fatalf("expected 1 metric after unregister, got %d", len(metrics))
	}
	if metrics[0].Name != "metric2" {
		t.Fatalf("expected metric2, got %s", metrics[0].Name)
	}
}

func TestConcurrentGatherAndUnregister(t *testing.T) {
	r := NewRegistry()
	for i := 0; i < 100; i++ {
		name := fmt.Sprintf("metric_%d", i)
		r.Register(&testCollector{name: name, value: float64(i)})
	}

	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		for i := 0; i < 100; i++ {
			metrics, err := r.Gather()
			if err != nil {
				t.Errorf("Gather error: %v", err)
				return
			}
			seen := make(map[string]bool)
			for _, m := range metrics {
				if seen[m.Name] {
					t.Errorf("duplicate metric name: %s", m.Name)
					return
				}
				seen[m.Name] = true
			}
		}
	}()

	go func() {
		defer wg.Done()
		for i := 0; i < 100; i++ {
			name := fmt.Sprintf("metric_%d", i%100)
			r.Unregister(name)
			r.Register(&testCollector{name: name, value: float64(i)})
		}
	}()

	wg.Wait()
}
