package sheepio

import (
	"context"
	"errors"
	"testing"
	"time"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	waTypes "go.mau.fi/whatsmeow/types"
)

type fakeWAClient struct {
	loggedIn bool
	sendErr  error
	pairErr  error
}

func (f *fakeWAClient) Connect() error { return nil }
func (f *fakeWAClient) Disconnect()    {}
func (f *fakeWAClient) IsLoggedIn() bool {
	return f.loggedIn
}
func (f *fakeWAClient) AddEventHandler(handler whatsmeow.EventHandler) uint32 {
	return 1
}
func (f *fakeWAClient) GetQRChannel(ctx context.Context) (<-chan whatsmeow.QRChannelItem, error) {
	ch := make(chan whatsmeow.QRChannelItem)
	close(ch)
	return ch, nil
}
func (f *fakeWAClient) PairPhone(ctx context.Context, phone string, showPushNotification bool, clientType whatsmeow.PairClientType, clientDisplayName string) (string, error) {
	if f.pairErr != nil {
		return "", f.pairErr
	}
	return "ABC-123", nil
}
func (f *fakeWAClient) SendMessage(ctx context.Context, to waTypes.JID, message *waE2E.Message, extra ...whatsmeow.SendRequestExtra) (whatsmeow.SendResponse, error) {
	if f.sendErr != nil {
		return whatsmeow.SendResponse{}, f.sendErr
	}
	return whatsmeow.SendResponse{}, nil
}

func newTestClient(t *testing.T, mode Mode) *Client {
	t.Helper()

	fake := &fakeWAClient{}
	c := &Client{
		opts: Options{
			AuthDBPath:    "test.db",
			Mode:          mode,
			BusBufferSize: 1,
			SendTimeout:   time.Second,
			PairCodeTTL:   5 * time.Second,
			ReconnectPolicy: ReconnectPolicy{
				Base: time.Second,
				Max:  10 * time.Second,
			},
		},
		bus:               NewMessageBus(1),
		logger:            stdLogger{},
		factory:           func(ctx context.Context, authDBPath string) (waClient, error) { return fake, nil },
		wa:                fake,
		reconnectRequests: make(chan string, 1),
		status: Status{
			State:  StatusAwaitingPhonePairing,
			Reason: StatusAwaitingPhonePairing,
		},
	}
	return c
}

func TestSendModeGating(t *testing.T) {
	t.Parallel()

	c := newTestClient(t, ModeReceive)
	c.started.Store(true)
	err := c.Send(context.Background(), OutgoingMessage{Chat: "123@s.whatsapp.net", Text: "hi", CreatedAt: time.Now().UnixMilli()})
	if !errors.Is(err, ErrSendDisabled) {
		t.Fatalf("expected ErrSendDisabled, got %v", err)
	}
}

func TestPairCodeCacheAndExpiry(t *testing.T) {
	t.Parallel()

	c := newTestClient(t, ModeBidirectional)
	c.markPairingReady()

	code1, ttl1, err := c.PairCode(context.Background(), "15551230000")
	if err != nil {
		t.Fatalf("pair code failed: %v", err)
	}
	if code1 == "" || ttl1 <= 0 {
		t.Fatalf("unexpected pair response: code=%q ttl=%d", code1, ttl1)
	}

	code2, _, err := c.PairCode(context.Background(), "15551230000")
	if err != nil {
		t.Fatalf("cached pair code failed: %v", err)
	}
	if code1 != code2 {
		t.Fatalf("expected cached code %q got %q", code1, code2)
	}

	c.stateMu.Lock()
	c.currentPairCodeExp = time.Now().Add(-1 * time.Second)
	c.stateMu.Unlock()

	code3, _, err := c.PairCode(context.Background(), "15551230000")
	if err != nil {
		t.Fatalf("pair code after expiry failed: %v", err)
	}
	if code3 == "" {
		t.Fatalf("expected regenerated code")
	}
}

func TestResetAuthStateTransition(t *testing.T) {
	t.Parallel()

	c := newTestClient(t, ModeBidirectional)
	c.authed.Store(true)
	if err := c.ResetAuth(context.Background()); err != nil {
		t.Fatalf("reset auth failed: %v", err)
	}

	if c.IsAuthenticated() {
		t.Fatalf("expected auth false after reset")
	}
	status := c.Status()
	if status.State != StatusAuthResetRequested {
		t.Fatalf("expected state %s got %s", StatusAuthResetRequested, status.State)
	}
}
