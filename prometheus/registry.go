package prometheus

import "sync"

type Metric struct {
	Name  string
	Value float64
}

type Collector interface {
	Collect() []Metric
	Name() string
}

type Registry struct {
	mu         sync.RWMutex
	collectors map[string]Collector
}

func NewRegistry() *Registry {
	return &Registry{
		collectors: make(map[string]Collector),
	}
}

func (r *Registry) Register(c Collector) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.collectors[c.Name()] = c
}

func (r *Registry) Unregister(name string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.collectors, name)
}

func (r *Registry) Gather() ([]Metric, error) {
	r.mu.RLock()
	snapshot := make([]Collector, 0, len(r.collectors))
	for _, c := range r.collectors {
		snapshot = append(snapshot, c)
	}
	r.mu.RUnlock()

	var metrics []Metric
	for _, c := range snapshot {
		metrics = append(metrics, c.Collect()...)
	}
	return metrics, nil
}
