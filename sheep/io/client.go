package sheepio

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/store/sqlstore"
	waTypes "go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	waLog "go.mau.fi/whatsmeow/util/log"
	"google.golang.org/protobuf/proto"
	_ "modernc.org/sqlite"
)

var (
	ErrPairingNotReady      = errors.New("whatsapp pairing is not ready")
	ErrAlreadyAuthenticated = errors.New("whatsapp already authenticated")
	ErrInvalidPhone         = errors.New("invalid phone number for pairing")
	ErrSendDisabled         = errors.New("whatsapp send mode is disabled")
	ErrReceiveDisabled      = errors.New("whatsapp receive mode is disabled")
	ErrNotStarted           = errors.New("whatsapp client not started")
)

type waClient interface {
	Connect() error
	Disconnect()
	IsLoggedIn() bool
	AddEventHandler(handler whatsmeow.EventHandler) uint32
	GetQRChannel(ctx context.Context) (<-chan whatsmeow.QRChannelItem, error)
	PairPhone(ctx context.Context, phone string, showPushNotification bool, clientType whatsmeow.PairClientType, clientDisplayName string) (string, error)
	SendMessage(ctx context.Context, to waTypes.JID, message *waE2E.Message, extra ...whatsmeow.SendRequestExtra) (whatsmeow.SendResponse, error)
}

type waFactory func(ctx context.Context, authDBPath string) (waClient, error)

// Client is an importable WhatsApp IO client.
type Client struct {
	opts Options
	bus  *MessageBus

	logger Logger

	factory waFactory
	waMu    sync.RWMutex
	wa      waClient

	started atomic.Bool
	authed  atomic.Bool

	ctx    context.Context
	cancel context.CancelFunc

	reconnectRequests chan string

	stateMu              sync.RWMutex
	status               Status
	pairingReadyForPhone bool
	currentPairCode      string
	currentPairCodePhone string
	currentPairCodeExp   time.Time
}

// NewClient creates a configured WhatsApp IO client.
func NewClient(opts Options) (*Client, error) {
	if opts.AuthDBPath == "" {
		return nil, errors.New("auth DB path is required")
	}
	opts.setDefaults()

	logger := opts.Logger
	if logger == nil {
		logger = stdLogger{}
	}

	c := &Client{
		opts:              opts,
		bus:               NewMessageBus(opts.BusBufferSize),
		logger:            logger,
		factory:           createWhatsMeowClient,
		reconnectRequests: make(chan string, 1),
		status: Status{
			State:  StatusAwaitingPhonePairing,
			Reason: StatusAwaitingPhonePairing,
		},
	}

	wa, err := c.factory(context.Background(), opts.AuthDBPath)
	if err != nil {
		return nil, err
	}
	c.wa = wa
	c.wa.AddEventHandler(c.handleEvent)
	if c.wa.IsLoggedIn() {
		c.authed.Store(true)
		c.setStatus(StatusAuthenticated, StatusAuthenticated, "")
	}

	return c, nil
}

// Start runs connection lifecycle and mode-allowed workers.
func (c *Client) Start(ctx context.Context) error {
	if !c.started.CompareAndSwap(false, true) {
		return nil
	}

	c.ctx, c.cancel = context.WithCancel(ctx)
	go c.runConnectionManager(c.ctx)
	if c.opts.Mode.allowsSend() {
		go c.consumeOutgoing(c.ctx)
	}
	c.requestReconnect("startup")

	return nil
}

// Stop terminates background workers and disconnects transport.
func (c *Client) Stop() {
	if c.cancel != nil {
		c.cancel()
	}
	c.getWA().Disconnect()
	c.started.Store(false)
}

// IsAuthenticated reports whether transport is authenticated and connected.
func (c *Client) IsAuthenticated() bool {
	return c.authed.Load()
}

// Incoming returns inbound message stream.
func (c *Client) Incoming() <-chan IncomingMessage {
	return c.bus.Incoming
}

// Outgoing returns outbound message sink.
func (c *Client) Outgoing() chan<- OutgoingMessage {
	return c.bus.Outgoing
}

// Send sends one message immediately, honoring mode and timeout.
func (c *Client) Send(ctx context.Context, msg OutgoingMessage) error {
	if !c.opts.Mode.allowsSend() {
		return ErrSendDisabled
	}
	if !c.started.Load() {
		return ErrNotStarted
	}

	jid, err := waTypes.ParseJID(msg.Chat)
	if err != nil {
		return err
	}

	msgCtx, cancel := context.WithTimeout(ctx, c.opts.SendTimeout)
	defer cancel()

	_, err = c.getWA().SendMessage(msgCtx, jid, &waE2E.Message{Conversation: proto.String(msg.Text)})
	return err
}

func (c *Client) consumeOutgoing(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case msg := <-c.bus.Outgoing:
			if err := c.Send(ctx, msg); err != nil {
				c.logger.Error("failed sending outgoing whatsapp message: " + err.Error())
			}
		}
	}
}

func (c *Client) runConnectionManager(ctx context.Context) {
	attempt := 0
	for {
		select {
		case <-ctx.Done():
			return
		case reason := <-c.reconnectRequests:
			if reason == "reset_auth" {
				c.getWA().Disconnect()
				if err := os.Remove(c.opts.AuthDBPath); err != nil && !errors.Is(err, os.ErrNotExist) {
					c.setStatus(StatusAuthResetFailed, StatusAuthResetFailed, err.Error())
					c.requestReconnect(StatusAuthResetFailed)
					continue
				}
				wa, err := c.factory(context.Background(), c.opts.AuthDBPath)
				if err != nil {
					c.setStatus(StatusAuthResetFailed, StatusAuthResetFailed, err.Error())
					c.requestReconnect(StatusAuthResetFailed)
					continue
				}
				wa.AddEventHandler(c.handleEvent)
				c.setWA(wa)
				attempt = 0
				reason = "startup"
				c.clearPairCodeState()
				c.setStatus(StatusAwaitingPhonePairing, StatusAwaitingPhonePairing, "")
			}

			if reason != "startup" {
				attempt++
				backoff := reconnectBackoff(c.opts.ReconnectPolicy.Base, c.opts.ReconnectPolicy.Max, attempt)
				c.setStatus(StatusReconnecting, StatusReconnecting, reason)
				if sleepErr := sleepWithContext(ctx, backoff); sleepErr != nil {
					return
				}
			}

			if err := c.startSession(ctx); err != nil {
				c.logger.Error("failed to start whatsapp session: " + err.Error())
				c.setStatus(StatusSessionStartFailed, StatusSessionStartFailed, err.Error())
				c.requestReconnect(StatusSessionStartFailed)
				continue
			}

			attempt = 0
		}
	}
}

func (c *Client) startSession(ctx context.Context) error {
	wa := c.getWA()
	wa.Disconnect()

	if wa.IsLoggedIn() {
		if err := wa.Connect(); err != nil {
			return err
		}
		c.authed.Store(true)
		c.setStatus(StatusAuthenticated, StatusAuthenticated, "")
		return nil
	}

	c.authed.Store(false)
	c.setStatus(StatusAwaitingPhonePairing, StatusAwaitingPhonePairing, "")
	pairingChan, err := wa.GetQRChannel(ctx)
	if err != nil {
		return err
	}
	if err := wa.Connect(); err != nil {
		return err
	}

	go c.consumePairingChannel(pairingChan)
	return nil
}

func (c *Client) consumePairingChannel(pairingChan <-chan whatsmeow.QRChannelItem) {
	for item := range pairingChan {
		switch item.Event {
		case "code":
			c.markPairingReady()
			c.setStatus(StatusPairingReady, StatusPairingReady, "")
		case "success":
			c.clearPairCodeState()
			c.setStatus(StatusAuthenticated, StatusAuthenticated, "")
		case "timeout":
			c.clearPairCodeState()
			c.setStatus(StatusTransportDropped, "pairing_timeout", "")
			c.requestReconnect("pairing_timeout")
		default:
			c.setStatus(c.Status().State, "pairing_event_"+item.Event, "")
		}
	}
}

func (c *Client) handleEvent(evt any) {
	switch v := evt.(type) {
	case *events.Connected:
		c.authed.Store(true)
		c.clearPairCodeState()
		c.setStatus(StatusAuthenticated, StatusAuthenticated, "")
	case *events.LoggedOut:
		c.authed.Store(false)
		c.clearPairCodeState()
		c.setStatus(StatusTransportDropped, StatusTransportDropped, "logged_out")
		c.requestReconnect("logged_out")
	case *events.Disconnected:
		c.authed.Store(false)
		c.clearPairCodeState()
		c.setStatus(StatusTransportDropped, StatusTransportDropped, "disconnected")
		c.requestReconnect("disconnected")
	case *events.Message:
		if !c.opts.Mode.allowsReceive() || v.Info.IsFromMe {
			return
		}
		incoming := mapIncomingMessage(v)
		select {
		case c.bus.Incoming <- incoming:
		default:
			c.logger.Warn("incoming message bus is full; dropping message")
		}
	}
}

func (c *Client) requestReconnect(reason string) {
	select {
	case c.reconnectRequests <- reason:
	default:
	}
}

func (c *Client) setWA(wa waClient) {
	c.waMu.Lock()
	c.wa = wa
	c.waMu.Unlock()
}

func (c *Client) getWA() waClient {
	c.waMu.RLock()
	defer c.waMu.RUnlock()
	return c.wa
}

func createWhatsMeowClient(ctx context.Context, authDBPath string) (waClient, error) {
	dsn := fmt.Sprintf("file:%s?_pragma=foreign_keys(1)", authDBPath)
	container, err := sqlstore.New(ctx, "sqlite", dsn, waLog.Stdout("SheepDB", "WARN", true))
	if err != nil {
		return nil, err
	}

	device, err := container.GetFirstDevice(ctx)
	if err != nil {
		return nil, err
	}

	return whatsmeow.NewClient(device, waLog.Stdout("SheepWA", "WARN", true)), nil
}

func sleepWithContext(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return nil
	}

	t := time.NewTimer(d)
	defer t.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}
