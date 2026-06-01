package storages

import "sync"

// PowerStore manages the system power state.
type PowerStore struct {
	mu    sync.RWMutex
	state string
}

func newPowerStore() *PowerStore {
	return &PowerStore{state: "Off"}
}

func (p *PowerStore) Get() string {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.state
}

func (p *PowerStore) Set(state string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.state = state
}
