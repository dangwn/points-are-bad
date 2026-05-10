package whatsapp

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/dangwn/points-are-bad/points-are-bad/config"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/platform/services/redis"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/shared/logging"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types/events"
	"google.golang.org/protobuf/proto"
)

var errVerificationQueueFull = errors.New("verification queue is full")

var (
	ErrPairingNotReady        = errors.New("whatsapp pairing is not ready")
	ErrWhatsAppDisabled       = errors.New("whatsapp is disabled")
	ErrAlreadyAuthenticated   = errors.New("whatsapp already authenticated")
	ErrPhonePairingFailed     = errors.New("failed to create phone pairing code")
	ErrInvalidPhoneForPairing = errors.New("invalid phone number for pairing")
)

const (
	pairCodeLifetimeSeconds = 150
	reconnectMaxBackoff     = 10 * time.Second
	reconnectBaseBackoff    = 1 * time.Second
	reconnectReasonStartup  = "startup"
	reconnectReasonReset    = "reset_auth"
)

// DeliveryHandler processes queued WhatsApp verification requests.
type DeliveryHandler struct {
	client      Client
	redis       redis.AbstractRedisClient
	logger      *logging.Logger
	queue       chan VerificationMessage
	sendTimeout time.Duration
	baseCtx     context.Context

	authenticated atomic.Bool

	pairMu                 sync.RWMutex
	pairingReadyForPhone   bool
	currentPairCode        string
	currentPairCodePhone   string
	currentPairCodeExpires time.Time
	pairingReason          string

	reconnectRequests chan string
}

// NewDeliveryHandler creates a WhatsApp delivery handler.
func NewDeliveryHandler(ctx context.Context, redisConfig *redis.RedisConfig) (*DeliveryHandler, error) {
	var redisClient redis.AbstractRedisClient
	if redisConfig == nil {
		redisClient = redis.NewLocalClient(true)
	} else {
		redisClient = redis.NewClient(redisConfig)
	}

	queueSize := config.WhatsAppQueueSize
	if queueSize <= 0 {
		queueSize = defaultVerificationQueueSize
	}

	h := &DeliveryHandler{
		redis:             redisClient,
		logger:            logging.NewLogger(),
		queue:             make(chan VerificationMessage, queueSize),
		sendTimeout:       time.Duration(config.WhatsAppSendTimeoutSeconds) * time.Second,
		baseCtx:           ctx,
		reconnectRequests: make(chan string, 1),
	}

	if !config.WhatsAppEnabled {
		h.setPairingReason("whatsapp_disabled")
		return h, nil
	}

	client, err := createClient(ctx, config.WhatsAppAuthDBPath)
	if err != nil {
		return nil, err
	}

	h.client = client
	h.client.AddEventHandler(h.handleEvent)
	h.authenticated.Store(h.client.IsLoggedIn())
	if h.client.IsLoggedIn() {
		h.setPairingState("authenticated")
	} else {
		h.setPairingState("awaiting_phone_pairing")
	}
	return h, nil
}

// Enqueue adds a phone number verification request to the bounded worker queue.
func (h *DeliveryHandler) Enqueue(phoneNumber string) error {
	select {
	case h.queue <- VerificationMessage{PhoneNumber: phoneNumber, CreatedAt: time.Now()}:
		return nil
	default:
		return errVerificationQueueFull
	}
}

// VerifyRecipient checks whether a canonical phone number is reachable on WhatsApp.
func (h *DeliveryHandler) VerifyRecipient(phoneNumber string) error {
	if !config.WhatsAppEnabled || h.client == nil {
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), h.sendTimeout)
	defer cancel()

	_, err := resolveJID(ctx, h.client, phoneNumber)
	return err
}

// Run starts the async worker and WhatsApp connection lifecycle.
func (h *DeliveryHandler) Run(ctx context.Context) error {
	if config.WhatsAppEnabled && h.client != nil {
		go h.runConnectionManager(ctx)
		h.requestReconnect(reconnectReasonStartup)
	}

	go func() {
		for {
			select {
			case <-ctx.Done():
				if h.client != nil {
					h.client.Disconnect()
				}
				return
			case msg := <-h.queue:
				h.process(msg)
			}
		}
	}()

	return nil
}

// IsAuthenticated reports if the WhatsApp session is currently connected/authenticated.
func (h *DeliveryHandler) IsAuthenticated() bool {
	return h.authenticated.Load()
}

// CreatePhonePairingCode creates or returns a current phone-link pairing code.
func (h *DeliveryHandler) CreatePhonePairingCode(phoneNumber string) (string, int, error) {
	if !config.WhatsAppEnabled || h.client == nil {
		h.setPairingReason("whatsapp_disabled")
		return "", 0, ErrWhatsAppDisabled
	}
	if phoneNumber == "" {
		return "", 0, ErrInvalidPhoneForPairing
	}
	if h.authenticated.Load() {
		h.setPairingReason("authenticated")
		return "", 0, ErrAlreadyAuthenticated
	}

	h.pairMu.Lock()
	if h.currentPairCode != "" && h.currentPairCodePhone == phoneNumber {
		remaining := int(time.Until(h.currentPairCodeExpires).Seconds())
		if remaining > 0 {
			h.pairingReason = "pair_code_available"
			code := h.currentPairCode
			h.pairMu.Unlock()
			return code, remaining, nil
		}
		h.currentPairCode = ""
		h.currentPairCodePhone = ""
		h.currentPairCodeExpires = time.Time{}
	}
	ready := h.pairingReadyForPhone
	h.pairMu.Unlock()

	if !ready {
		h.setPairingReason("pairing_not_ready")
		return "", 0, ErrPairingNotReady
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	code, err := h.client.PairPhone(ctx, phoneNumber, true, whatsmeow.PairClientChrome, "Chrome (Linux)")
	if err != nil {
		h.setPairingReason("pair_code_generation_failed")
		return "", 0, fmt.Errorf("%w: %v", ErrPhonePairingFailed, err)
	}

	h.pairMu.Lock()
	h.currentPairCode = code
	h.currentPairCodePhone = phoneNumber
	h.currentPairCodeExpires = time.Now().Add(pairCodeLifetimeSeconds * time.Second)
	h.pairingReason = "pair_code_available"
	h.pairMu.Unlock()

	return code, pairCodeLifetimeSeconds, nil
}

// PairingReason returns the current machine-readable pairing reason for diagnostics.
func (h *DeliveryHandler) PairingReason() string {
	h.pairMu.RLock()
	defer h.pairMu.RUnlock()
	if h.pairingReason == "" {
		return "unknown"
	}

	return h.pairingReason
}

func (h *DeliveryHandler) setPairingReason(reason string) {
	h.pairMu.Lock()
	h.pairingReason = reason
	h.pairMu.Unlock()
}

func (h *DeliveryHandler) setPairingState(reason string) {
	h.pairMu.Lock()
	h.pairingReason = reason
	h.pairMu.Unlock()
}

func (h *DeliveryHandler) requestReconnect(reason string) {
	if !config.WhatsAppEnabled || h.client == nil {
		return
	}

	select {
	case h.reconnectRequests <- reason:
	default:
	}
}

// ResetAuth disconnects the current WhatsApp client, removes persisted auth, and starts a fresh pairing flow.
func (h *DeliveryHandler) ResetAuth() error {
	if !config.WhatsAppEnabled || h.client == nil {
		return ErrWhatsAppDisabled
	}

	h.pairMu.Lock()
	h.clearPairCodeStateLocked()
	h.pairingReason = "auth_reset_requested"
	h.pairMu.Unlock()
	h.authenticated.Store(false)
	h.requestReconnect(reconnectReasonReset)
	h.logger.Warning("whatsapp auth reset: local session cleared; re-authentication required")

	return nil
}

func (h *DeliveryHandler) reconnectBackoff(attempt int) time.Duration {
	if attempt <= 0 {
		return 0
	}

	backoff := reconnectBaseBackoff * time.Duration(1<<(attempt-1))
	if backoff > reconnectMaxBackoff {
		return reconnectMaxBackoff
	}

	return backoff
}

func (h *DeliveryHandler) runConnectionManager(ctx context.Context) {
	attempt := 0
	for {
		select {
		case <-ctx.Done():
			return
		case reason := <-h.reconnectRequests:
			if reason == reconnectReasonReset {
				h.client.Disconnect()
				if err := os.Remove(config.WhatsAppAuthDBPath); err != nil && !errors.Is(err, os.ErrNotExist) {
					h.logger.Error("whatsapp auth reset failed removing auth db: " + err.Error())
					h.setPairingReason("auth_reset_failed")
					h.requestReconnect("auth_reset_failed")
					continue
				}
				client, err := createClient(h.baseCtx, config.WhatsAppAuthDBPath)
				if err != nil {
					h.logger.Error("whatsapp auth reset failed creating client: " + err.Error())
					h.setPairingReason("auth_reset_failed")
					h.requestReconnect("auth_reset_failed")
					continue
				}
				h.client = client
				h.client.AddEventHandler(h.handleEvent)
				h.setPairingState("awaiting_phone_pairing")
				attempt = 0
				reason = reconnectReasonStartup
			}

			if reason != reconnectReasonStartup {
				attempt++
				backoff := h.reconnectBackoff(attempt)
				h.logger.Warning(fmt.Sprintf("whatsapp reconnect scheduled: reason=%s attempt=%d backoff=%s", reason, attempt, backoff))
				h.setPairingState("reconnecting")
				if err := sleepWithContext(ctx, backoff); err != nil {
					return
				}
			}

			if err := h.startSession(ctx); err != nil {
				h.logger.Error("whatsapp session start failed: " + err.Error())
				h.setPairingReason("session_start_failed")
				h.requestReconnect("session_start_failed")
				continue
			}

			attempt = 0
		}
	}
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

func (h *DeliveryHandler) startSession(ctx context.Context) error {
	if h.client == nil {
		return nil
	}

	h.client.Disconnect()

	if h.client.IsLoggedIn() {
		h.logger.Info("whatsapp connect: authenticated session found")
		h.setPairingState("authenticated")
		return h.client.Connect()
	}

	h.logger.Info("whatsapp connect: awaiting phone pairing")
	h.setPairingState("awaiting_phone_pairing")

	pairingChan, err := h.client.GetQRChannel(ctx)
	if err != nil {
		return err
	}
	if err := h.client.Connect(); err != nil {
		return err
	}

	go h.consumePairingChannel(pairingChan)
	return nil
}

func (h *DeliveryHandler) consumePairingChannel(pairingChan <-chan whatsmeow.QRChannelItem) {
	for item := range pairingChan {
		switch item.Event {
		case "code":
			h.logger.Info("whatsapp pairing ready event: code")
			h.setPairingState("pairing_ready")
			h.markPairingReady()
		case "success":
			h.logger.Info("whatsapp pairing event: success")
			h.setPairingState("pairing_success")
			h.clearPairCodeState()
		case "timeout":
			h.logger.Warning("whatsapp pairing event: timeout")
			h.setPairingState("pairing_timeout")
			h.clearPairCodeState()
			h.requestReconnect("pairing_timeout")
		default:
			h.logger.Info("whatsapp pairing event: " + item.Event)
			h.setPairingReason("pairing_event_" + item.Event)
		}
	}
}

func (h *DeliveryHandler) process(msg VerificationMessage) {
	if msg.PhoneNumber == "" {
		h.logger.Error("invalid verification payload")
		return
	}

	token := h.createUserToken()
	if err := h.redis.Set(token, msg.PhoneNumber, config.TokenRedisExpTime); err != nil {
		h.logger.Error("failed to write verification token to redis: " + err.Error())
		return
	}

	if !config.WhatsAppEnabled || h.client == nil {
		h.logger.Info("Signup link for [" + msg.PhoneNumber + "]: " + config.SignupTokenURL + token)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), h.sendTimeout)
	defer cancel()

	jid, err := resolveJID(ctx, h.client, msg.PhoneNumber)
	if err != nil {
		h.logger.Error(err)
		return
	}

	message := &waE2E.Message{Conversation: proto.String(config.VerificationMessageBase + config.SignupTokenURL + token)}
	if _, err := h.client.SendMessage(ctx, jid, message); err != nil {
		h.logger.Error(err)
		return
	}

	h.logger.Info(fmt.Sprintf("Verification WhatsApp sent to %s", jid.String()))
}

func (h *DeliveryHandler) createUserToken() string {
	for {
		token := createVerificationToken()
		if s, err := h.redis.Get(token); s == "" && err != nil {
			return token
		}
	}
}

func (h *DeliveryHandler) handleEvent(evt any) {
	switch evt.(type) {
	case *events.Connected:
		h.logger.Info("whatsapp event: connected")
		h.authenticated.Store(true)
		h.setPairingState("authenticated")
		h.clearPairCodeState()
	case *events.LoggedOut:
		h.logger.Warning("whatsapp event: disconnected or logged out")
		h.authenticated.Store(false)
		h.setPairingState("transport_dropped")
		h.clearPairCodeState()
		h.requestReconnect("logged_out")
	case *events.Disconnected:
		h.logger.Warning("whatsapp event: disconnected or logged out")
		h.authenticated.Store(false)
		h.setPairingState("transport_dropped")
		h.clearPairCodeState()
		h.requestReconnect("disconnected")
	}
}

func (h *DeliveryHandler) markPairingReady() {
	h.pairMu.Lock()
	h.markPairingReadyLocked()
	h.pairMu.Unlock()
}

func (h *DeliveryHandler) markPairingReadyLocked() {
	h.pairingReadyForPhone = true
	h.currentPairCode = ""
	h.currentPairCodePhone = ""
	h.currentPairCodeExpires = time.Time{}
}

func (h *DeliveryHandler) clearPairCodeState() {
	h.pairMu.Lock()
	h.clearPairCodeStateLocked()
	h.pairMu.Unlock()
}

func (h *DeliveryHandler) clearPairCodeStateLocked() {
	h.pairingReadyForPhone = false
	h.currentPairCode = ""
	h.currentPairCodePhone = ""
	h.currentPairCodeExpires = time.Time{}
}
