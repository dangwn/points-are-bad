package platform

import (
	"sync"
	"testing"
	"time"
)

type mockRedisFlushCounter struct {
	flushCount int
	mu         sync.Mutex
}

func (m *mockRedisFlushCounter) Get(key string) (string, error) { return "", nil }
func (m *mockRedisFlushCounter) Set(key string, value interface{}, exp time.Duration) error {
	return nil
}
func (m *mockRedisFlushCounter) Del(keys ...string) error { return nil }
func (m *mockRedisFlushCounter) FlushAll() error {
	m.mu.Lock()
	m.flushCount++
	m.mu.Unlock()
	return nil
}
func (m *mockRedisFlushCounter) getFlushCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.flushCount
}

func newTestState() map[GlobalStateKey]any {
	return map[GlobalStateKey]any{
		PredictionCutoffHoursBefore: &StateVariable[int]{},
		AcceptNewUsers:              &StateVariable[bool]{},
	}
}

func TestPABApi_AcceptNewUsers_DefaultFalse(t *testing.T) {
	p := &PABApi{state: newTestState()}
	if p.GetAcceptNewUsers() != false {
		t.Fatal("expected default acceptNewUsers to be false")
	}
}

func TestPABApi_AcceptNewUsers_NilStateReturnsFalse(t *testing.T) {
	p := &PABApi{}
	if p.GetAcceptNewUsers() != false {
		t.Fatal("expected nil state to return false for acceptNewUsers")
	}
}

func TestPABApi_PredictionCutoff_NilStateReturnsZero(t *testing.T) {
	p := &PABApi{}
	if p.GetPredictionCutoffHoursBefore() != 0 {
		t.Fatal("expected nil state to return 0 for cutoff")
	}
}

func TestPABApi_SetAcceptNewUsers_FlushesRedis(t *testing.T) {
	mock := &mockRedisFlushCounter{}
	p := &PABApi{Redis: mock, state: newTestState()}

	p.SetAcceptNewUsers(true)

	if !p.GetAcceptNewUsers() {
		t.Fatal("expected acceptNewUsers to be true after set")
	}
	if mock.getFlushCount() != 1 {
		t.Fatalf("expected FlushAll called once, got %d", mock.getFlushCount())
	}
}

func TestPABApi_SetPredictionCutoff_FlushesRedis(t *testing.T) {
	mock := &mockRedisFlushCounter{}
	p := &PABApi{Redis: mock, state: newTestState()}

	p.SetPredictionCutoffHoursBefore(6)

	if p.GetPredictionCutoffHoursBefore() != 6 {
		t.Fatalf("expected cutoff to be 6, got %d", p.GetPredictionCutoffHoursBefore())
	}
	if mock.getFlushCount() != 1 {
		t.Fatalf("expected FlushAll called once, got %d", mock.getFlushCount())
	}
}

func TestPABApi_SetAcceptNewUsers_ThreadSafe(t *testing.T) {
	mock := &mockRedisFlushCounter{}
	p := &PABApi{Redis: mock, state: newTestState()}

	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(val bool) {
			defer wg.Done()
			p.SetAcceptNewUsers(val)
		}(i%2 == 0)
	}
	wg.Wait()

	_ = p.GetAcceptNewUsers()
	if mock.getFlushCount() != 100 {
		t.Fatalf("expected 100 flush calls, got %d", mock.getFlushCount())
	}
}

func TestStateVariable_GetSet(t *testing.T) {
	sv := &StateVariable[string]{value: "hello"}
	if sv.Get() != "hello" {
		t.Fatalf("expected 'hello', got %q", sv.Get())
	}
	sv.Set("world")
	if sv.Get() != "world" {
		t.Fatalf("expected 'world', got %q", sv.Get())
	}
}
