package whatsappmq

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/rabbitmq/amqp091-go"
)

type fakeRedisClient struct {
	mu      sync.Mutex
	store   map[string]string
	setKeys []string
	delKeys []string
}

func newFakeRedisClient() *fakeRedisClient {
	return &fakeRedisClient{store: map[string]string{}}
}

func (f *fakeRedisClient) Get(key string) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	v, ok := f.store[key]
	if !ok {
		return "", errors.New("not found")
	}

	return v, nil
}

func (f *fakeRedisClient) Set(key string, value interface{}, _ time.Duration) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	v, _ := value.(string)
	f.store[key] = v
	f.setKeys = append(f.setKeys, key)
	return nil
}

func (f *fakeRedisClient) Del(keys ...string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, key := range keys {
		delete(f.store, key)
		f.delKeys = append(f.delKeys, key)
	}
	return nil
}

func (f *fakeRedisClient) FlushAll() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.store = map[string]string{}
	return nil
}

type fakeDialer struct {
	mu      sync.Mutex
	conns   []*fakeAMQPConnection
	callIdx int
}

func (f *fakeDialer) dial(_ string) (amqpConnection, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.callIdx >= len(f.conns) {
		return nil, errors.New("no more fake connections")
	}
	conn := f.conns[f.callIdx]
	f.callIdx++
	return conn, nil
}

func (f *fakeDialer) calls() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.callIdx
}

type fakeAMQPConnection struct {
	mu        sync.Mutex
	channel   *fakeAMQPChannel
	chanErr   error
	closed    bool
	closeOnce sync.Once
	notify    chan *amqp091.Error
	closeCnt  int
}

func newFakeAMQPConnection(channel *fakeAMQPChannel) *fakeAMQPConnection {
	return &fakeAMQPConnection{channel: channel, notify: make(chan *amqp091.Error, 1)}
}

func (f *fakeAMQPConnection) Channel() (amqpChannel, error) {
	if f.chanErr != nil {
		return nil, f.chanErr
	}
	return f.channel, nil
}

func (f *fakeAMQPConnection) Close() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.closed = true
	f.closeCnt++
	f.closeOnce.Do(func() {
		close(f.notify)
	})
	return nil
}

func (f *fakeAMQPConnection) IsClosed() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.closed
}

func (f *fakeAMQPConnection) NotifyClose(receiver chan *amqp091.Error) chan *amqp091.Error {
	f.notify = receiver
	return receiver
}

type fakeAMQPChannel struct {
	mu sync.Mutex

	publishErr error
	closed     bool
	closeOnce  sync.Once
	notify     chan *amqp091.Error

	publishCalls int
	closeCnt     int
}

func newFakeAMQPChannel() *fakeAMQPChannel {
	return &fakeAMQPChannel{notify: make(chan *amqp091.Error, 1)}
}

func (f *fakeAMQPChannel) ExchangeDeclare(_ string, _ string, _ bool, _ bool, _ bool, _ bool, _ amqp091.Table) error {
	return nil
}

func (f *fakeAMQPChannel) QueueDeclare(_ string, _ bool, _ bool, _ bool, _ bool, _ amqp091.Table) (amqp091.Queue, error) {
	return amqp091.Queue{}, nil
}

func (f *fakeAMQPChannel) QueueBind(_ string, _ string, _ string, _ bool, _ amqp091.Table) error {
	return nil
}

func (f *fakeAMQPChannel) PublishWithContext(_ context.Context, _ string, _ string, _ bool, _ bool, _ amqp091.Publishing) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.publishCalls++
	return f.publishErr
}

func (f *fakeAMQPChannel) Close() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.closed = true
	f.closeCnt++
	f.closeOnce.Do(func() {
		close(f.notify)
	})
	return nil
}

func (f *fakeAMQPChannel) IsClosed() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.closed
}

func (f *fakeAMQPChannel) NotifyClose(receiver chan *amqp091.Error) chan *amqp091.Error {
	f.notify = receiver
	return receiver
}

func TestPublishWithRetry_ReconnectsAndRecovers(t *testing.T) {
	firstChannel := newFakeAMQPChannel()
	firstChannel.publishErr = errors.New("publish failed")
	secondChannel := newFakeAMQPChannel()

	firstConn := newFakeAMQPConnection(firstChannel)
	secondConn := newFakeAMQPConnection(secondChannel)
	dialer := &fakeDialer{conns: []*fakeAMQPConnection{firstConn, secondConn}}

	s := &Sender{
		redis:              newFakeRedisClient(),
		cfg:                Config{URL: "amqp://test", Exchange: "whatsapp-io", RoutingKey: "outgoing-messages"},
		dial:               dialer.dial,
		publishTimeout:     20 * time.Millisecond,
		maxPublishAttempts: 2,
		retryBaseDelay:     0,
		retryMaxDelay:      0,
		sleep:              func(time.Duration) {},
	}

	err := s.publishWithRetry([]byte("payload"))
	if err != nil {
		t.Fatalf("expected retry publish to succeed, got error: %v", err)
	}

	if dialer.calls() != 2 {
		t.Fatalf("expected 2 dial attempts, got %d", dialer.calls())
	}
	if firstChannel.publishCalls != 1 {
		t.Fatalf("expected first channel publish count 1, got %d", firstChannel.publishCalls)
	}
	if secondChannel.publishCalls != 1 {
		t.Fatalf("expected second channel publish count 1, got %d", secondChannel.publishCalls)
	}
}

func TestPublishWithRetry_ExhaustedReturnsError(t *testing.T) {
	publishErr := errors.New("still failing")
	firstChannel := newFakeAMQPChannel()
	firstChannel.publishErr = publishErr
	secondChannel := newFakeAMQPChannel()
	secondChannel.publishErr = publishErr

	dialer := &fakeDialer{conns: []*fakeAMQPConnection{newFakeAMQPConnection(firstChannel), newFakeAMQPConnection(secondChannel)}}

	s := &Sender{
		redis:              newFakeRedisClient(),
		cfg:                Config{URL: "amqp://test", Exchange: "whatsapp-io", RoutingKey: "outgoing-messages"},
		dial:               dialer.dial,
		publishTimeout:     20 * time.Millisecond,
		maxPublishAttempts: 2,
		retryBaseDelay:     0,
		retryMaxDelay:      0,
		sleep:              func(time.Duration) {},
	}

	err := s.publishWithRetry([]byte("payload"))
	if !errors.Is(err, publishErr) {
		t.Fatalf("expected publish error %q, got %v", publishErr, err)
	}
	if dialer.calls() != 2 {
		t.Fatalf("expected 2 dial attempts, got %d", dialer.calls())
	}
}

func TestEnqueue_PublishFailureCleansToken(t *testing.T) {
	redisClient := newFakeRedisClient()
	channel := newFakeAMQPChannel()
	channel.publishErr = errors.New("publish down")
	conn := newFakeAMQPConnection(channel)
	dialer := &fakeDialer{conns: []*fakeAMQPConnection{conn}}

	s := &Sender{
		redis:              redisClient,
		cfg:                Config{URL: "amqp://test", Exchange: "whatsapp-io", RoutingKey: "outgoing-messages"},
		dial:               dialer.dial,
		publishTimeout:     20 * time.Millisecond,
		maxPublishAttempts: 1,
		retryBaseDelay:     0,
		retryMaxDelay:      0,
		sleep:              func(time.Duration) {},
	}

	err := s.Enqueue("447700900000")
	if err == nil {
		t.Fatal("expected enqueue to fail when publish fails")
	}

	if len(redisClient.setKeys) != 1 {
		t.Fatalf("expected one token set call, got %d", len(redisClient.setKeys))
	}
	if len(redisClient.delKeys) != 1 {
		t.Fatalf("expected one token cleanup del call, got %d", len(redisClient.delKeys))
	}
	if redisClient.setKeys[0] != redisClient.delKeys[0] {
		t.Fatalf("expected token cleanup to delete same key, set=%q del=%q", redisClient.setKeys[0], redisClient.delKeys[0])
	}
}

func TestEnsureConnected_ReusesHealthyConnection(t *testing.T) {
	channel := newFakeAMQPChannel()
	conn := newFakeAMQPConnection(channel)
	dialer := &fakeDialer{conns: []*fakeAMQPConnection{conn}}

	s := &Sender{
		redis:              newFakeRedisClient(),
		cfg:                Config{URL: "amqp://test", Exchange: "whatsapp-io", RoutingKey: "outgoing-messages"},
		dial:               dialer.dial,
		publishTimeout:     20 * time.Millisecond,
		maxPublishAttempts: 1,
		retryBaseDelay:     0,
		retryMaxDelay:      0,
		sleep:              func(time.Duration) {},
	}

	first, err := s.ensureConnected()
	if err != nil {
		t.Fatalf("expected first connect to succeed, got: %v", err)
	}
	second, err := s.ensureConnected()
	if err != nil {
		t.Fatalf("expected second ensure to succeed, got: %v", err)
	}

	if first != second {
		t.Fatal("expected ensureConnected to reuse same channel when healthy")
	}
	if dialer.calls() != 1 {
		t.Fatalf("expected dial to be called once, got %d", dialer.calls())
	}
}

func TestValidateConfig(t *testing.T) {
	tests := []struct {
		name    string
		cfg     Config
		wantErr bool
	}{
		{
			name: "valid",
			cfg: Config{
				URL:        "amqp://test",
				Exchange:   "whatsapp-io",
				RoutingKey: "outgoing-messages",
			},
		},
		{
			name: "missing url",
			cfg: Config{
				Exchange:   "whatsapp-io",
				RoutingKey: "outgoing-messages",
			},
			wantErr: true,
		},
		{
			name: "missing exchange",
			cfg: Config{
				URL:        "amqp://test",
				RoutingKey: "outgoing-messages",
			},
			wantErr: true,
		},
		{
			name: "missing routing key",
			cfg: Config{
				URL:      "amqp://test",
				Exchange: "whatsapp-io",
			},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := validateConfig(tc.cfg)
			if tc.wantErr && err == nil {
				t.Fatal("expected config validation error")
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("expected config validation success, got %v", err)
			}
		})
	}
}

func TestEnqueue_EmptyPhoneNumber(t *testing.T) {
	s := &Sender{redis: newFakeRedisClient()}

	err := s.Enqueue("   ")
	if err == nil {
		t.Fatal("expected enqueue to fail for empty phone number")
	}
}
