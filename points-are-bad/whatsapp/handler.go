package whatsapp

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/dangwn/points-are-bad/points-are-bad/config"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/platform/services/redis"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/shared/logging"
	qrcode "github.com/skip2/go-qrcode"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types/events"
	"google.golang.org/protobuf/proto"
)

var errVerificationQueueFull = errors.New("verification queue is full")

// DeliveryHandler processes queued WhatsApp verification requests.
type DeliveryHandler struct {
	client      Client
	redis       redis.AbstractRedisClient
	logger      *logging.Logger
	queue       chan VerificationMessage
	sendTimeout time.Duration

	authenticated atomic.Bool

	qrMu             sync.RWMutex
	currentQR        string
	currentQRExpires time.Time

	pairingRefreshInFlight atomic.Bool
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
		redis:       redisClient,
		logger:      logging.NewLogger(),
		queue:       make(chan VerificationMessage, queueSize),
		sendTimeout: time.Duration(config.WhatsAppSendTimeoutSeconds) * time.Second,
	}

	if !config.WhatsAppEnabled {
		return h, nil
	}

	client, err := createClient(ctx, config.WhatsAppAuthDBPath)
	if err != nil {
		return nil, err
	}

	h.client = client
	h.client.AddEventHandler(h.handleEvent)
	h.authenticated.Store(h.client.IsLoggedIn())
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
		if err := h.connect(ctx); err != nil {
			return err
		}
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

// PairingStatus returns the current QR payload and remaining lifetime.
func (h *DeliveryHandler) PairingStatus() (string, int) {
	qr, remaining := h.currentQRState()
	if qr != "" && remaining > 0 {
		h.logger.Info(fmt.Sprintf("whatsapp pairing status: cached qr available (expires_in=%ds)", remaining))
		return qr, remaining
	}
	h.logger.Info("whatsapp pairing status: no cached qr, attempting refresh")

	if err := h.refreshPairingQR(); err != nil {
		h.logger.Error(err)
		return "", 0
	}

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		qr, remaining = h.currentQRState()
		if qr != "" && remaining > 0 {
			h.logger.Info(fmt.Sprintf("whatsapp pairing status: refreshed qr available (expires_in=%ds)", remaining))
			return qr, remaining
		}
		time.Sleep(100 * time.Millisecond)
	}
	h.logger.Warning("whatsapp pairing status: refresh attempted but qr still unavailable")

	return "", 0
}

func (h *DeliveryHandler) currentQRState() (string, int) {
	h.qrMu.RLock()
	defer h.qrMu.RUnlock()

	if h.currentQR == "" {
		return "", 0
	}

	remaining := int(time.Until(h.currentQRExpires).Seconds())
	if remaining < 0 {
		return "", 0
	}

	return h.currentQR, remaining
}

func (h *DeliveryHandler) refreshPairingQR() error {
	if config.WhatsAppEnabled == false || h.client == nil {
		h.logger.Warning("whatsapp pairing refresh skipped: whatsapp disabled or client unavailable")
		return nil
	}

	if !h.pairingRefreshInFlight.CompareAndSwap(false, true) {
		h.logger.Info("whatsapp pairing refresh skipped: refresh already in flight")
		return nil
	}
	defer h.pairingRefreshInFlight.Store(false)

	if h.client.IsLoggedIn() {
		h.logger.Info("whatsapp pairing refresh: client logged-in, reconnecting without qr flow")
		return h.client.Connect()
	}
	h.logger.Info("whatsapp pairing refresh: client not logged-in, starting qr flow")

	h.client.Disconnect()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	qrChan, err := h.client.GetQRChannel(ctx)
	if err != nil {
		h.logger.Error("whatsapp pairing refresh failed getting qr channel: " + err.Error())
		return err
	}

	if err := h.client.Connect(); err != nil {
		h.logger.Error("whatsapp pairing refresh failed connecting client: " + err.Error())
		return err
	}

	go h.consumeQR(qrChan)
	return nil
}

func (h *DeliveryHandler) connect(ctx context.Context) error {
	if h.client == nil {
		h.logger.Warning("whatsapp connect skipped: client unavailable")
		return nil
	}

	if h.client.IsLoggedIn() {
		h.logger.Info("whatsapp connect: logged-in session found, connecting")
		if err := h.client.Connect(); err != nil {
			return err
		}
		return nil
	}
	h.logger.Info("whatsapp connect: no logged-in session, waiting for qr pairing")

	qrChan, err := h.client.GetQRChannel(ctx)
	if err != nil {
		return err
	}
	if err := h.client.Connect(); err != nil {
		return err
	}

	go h.consumeQR(qrChan)
	return nil
}

func (h *DeliveryHandler) consumeQR(qrChan <-chan whatsmeow.QRChannelItem) {
	for item := range qrChan {
		switch item.Event {
		case "code":
			h.logger.Info("whatsapp qr event: code")
			h.storeQRPayload(item.Code)
		case "success":
			h.logger.Info("whatsapp qr event: success")
			h.clearQRPayload()
		case "timeout":
			h.logger.Warning("whatsapp qr event: timeout")
			h.clearQRPayload()
		default:
			h.logger.Info("whatsapp qr event: " + item.Event)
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
		h.clearQRPayload()
	case *events.LoggedOut, *events.Disconnected:
		h.logger.Warning("whatsapp event: disconnected or logged out")
		h.authenticated.Store(false)
	}
}

func (h *DeliveryHandler) storeQRPayload(code string) {
	if code == "" {
		return
	}

	pngData, err := qrcode.Encode(code, qrcode.Medium, 256)
	if err != nil {
		h.logger.Error(err)
		return
	}
	h.logger.Info("WhatsApp pairing code generated")

	qrDataURL := "data:image/png;base64," + base64.StdEncoding.EncodeToString(pngData)
	h.qrMu.Lock()
	h.currentQR = qrDataURL
	h.currentQRExpires = time.Now().Add(20 * time.Second)
	h.qrMu.Unlock()
}

func (h *DeliveryHandler) clearQRPayload() {
	h.qrMu.Lock()
	h.currentQR = ""
	h.currentQRExpires = time.Time{}
	h.qrMu.Unlock()
}
