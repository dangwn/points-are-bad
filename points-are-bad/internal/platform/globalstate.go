package platform

import "sync"

// StateVariable is a thread-safe container for a single value of type T.
type StateVariable[T any] struct {
	value T
	mu    sync.RWMutex
}

// Get returns the current value.
func (s *StateVariable[T]) Get() T {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.value
}

// Set updates the stored value.
func (s *StateVariable[T]) Set(v T) {
	s.mu.Lock()
	s.value = v
	s.mu.Unlock()
}

// GlobalStateKey identifies a global state variable.
type GlobalStateKey int

const (
	AcceptNewUsers GlobalStateKey = iota
	PredictionCutoffHoursBefore
)

// InitGlobalState initializes the state map with default values.
func (p *PABApi) InitGlobalState() {
	p.state = map[GlobalStateKey]any{
		PredictionCutoffHoursBefore: &StateVariable[int]{},
		AcceptNewUsers:              &StateVariable[bool]{},
	}
}
