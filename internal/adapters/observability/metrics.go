package observability

import (
	"sync"

	"github.com/bluzter/ticktick-ews-bridge/internal/application/ports/inbound"
)

type Snapshot struct {
	Runs       int
	FailedRuns int
	Created    int
	Updated    int
	Deduplicated int
	Deleted    int
	Skipped    int
	Ambiguous  int
	LastError  string
}

type Metrics struct {
	mu       sync.Mutex
	snapshot Snapshot
}

func NewMetrics() *Metrics {
	return &Metrics{}
}

func (m *Metrics) RecordSuccess(result inbound.SyncOnceResult) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.snapshot.Runs++
	m.snapshot.Created += len(result.Created)
	m.snapshot.Updated += len(result.Updated)
	m.snapshot.Deduplicated += len(result.Deduplicated)
	m.snapshot.Deleted += len(result.Deleted)
	m.snapshot.Skipped += len(result.Skipped)
	m.snapshot.Ambiguous += len(result.Ambiguous)
	m.snapshot.LastError = ""
}

func (m *Metrics) RecordFailure(err error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.snapshot.Runs++
	m.snapshot.FailedRuns++
	if err != nil {
		m.snapshot.LastError = err.Error()
	}
}

func (m *Metrics) Snapshot() Snapshot {
	m.mu.Lock()
	defer m.mu.Unlock()

	return m.snapshot
}
