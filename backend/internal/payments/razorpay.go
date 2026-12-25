package payments

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	razorpay "github.com/razorpay/razorpay-go"
)

type RazorpayProvider struct {
	client        *razorpay.Client
	keyID         string
	webhookSecret string
}

func NewRazorpayProvider(keyID, keySecret, webhookSecret string) *RazorpayProvider {
	return &RazorpayProvider{client: razorpay.NewClient(keyID, keySecret), keyID: keyID, webhookSecret: webhookSecret}
}

func (p *RazorpayProvider) Name() string { return "razorpay" }

func (p *RazorpayProvider) CreateCheckout(ctx context.Context, cp CheckoutParams) (Checkout, error) {
	receiptSuffix := cp.PurchaseID
	if len(receiptSuffix) > 8 {
		receiptSuffix = receiptSuffix[:8]
	}
	data := map[string]interface{}{
		"amount":   cp.AmountCents,
		"currency": cp.Currency,
		"receipt":  "purchase_" + receiptSuffix,
		"notes": map[string]interface{}{
			"purchase_id": cp.PurchaseID,
			"org_id":      cp.OrgID,
			"user_id":     cp.UserID,
			"course_id":   cp.CourseID,
		},
	}

	resp, err := p.client.Order.Create(data, nil)
	if err != nil {
		return Checkout{}, fmt.Errorf("payments: razorpay create order: %w", err)
	}
	orderID, _ := resp["id"].(string)
	if orderID == "" {
		return Checkout{}, fmt.Errorf("payments: razorpay create order: response missing id")
	}

	return Checkout{
		ProviderRef: orderID,
		ClientParams: map[string]string{
			"key_id":        p.keyID,
			"order_id":      orderID,
			"amount":        strconv.Itoa(cp.AmountCents),
			"currency":      cp.Currency,
			"name":          cp.CourseTitle,
			"prefill_email": cp.CustomerEmail,
		},
	}, nil
}

func (p *RazorpayProvider) Refund(ctx context.Context, paymentRef string, amountCents int) error {
	if _, err := p.client.Payment.Refund(paymentRef, amountCents, nil, nil); err != nil {
		return fmt.Errorf("payments: razorpay refund: %w", err)
	}
	return nil
}

const razorpayWebhookTolerance = 5 * time.Minute

type razorpayWebhookPayload struct {
	Event   string `json:"event"`
	Payload struct {
		Payment struct {
			Entity struct {
				ID        string `json:"id"`
				OrderID   string `json:"order_id"`
				InvoiceID string `json:"invoice_id"`
				Amount    int    `json:"amount"`
				Currency  string `json:"currency"`
			} `json:"entity"`
		} `json:"payment"`
		Refund struct {
			Entity struct {
				PaymentID string `json:"payment_id"`
				Amount    int    `json:"amount"`
				Currency  string `json:"currency"`
			} `json:"entity"`
		} `json:"refund"`
		Dispute struct {
			Entity struct {
				PaymentID string `json:"payment_id"`
			} `json:"entity"`
		} `json:"dispute"`
		Subscription struct {
			Entity razorpaySubscription `json:"entity"`
		} `json:"subscription"`
	} `json:"payload"`
	CreatedAt int64 `json:"created_at"`
}

func (p *RazorpayProvider) ParseWebhook(rawBody []byte, h http.Header) (Event, error) {
	if !verifyRazorpaySignature(rawBody, h.Get("X-Razorpay-Signature"), p.webhookSecret) {
		return Event{}, ErrInvalidSignature
	}

	var payload razorpayWebhookPayload
	if err := json.Unmarshal(rawBody, &payload); err != nil {
		return Event{}, fmt.Errorf("payments: razorpay decode webhook payload: %w", err)
	}

	if payload.CreatedAt == 0 || time.Since(time.Unix(payload.CreatedAt, 0)) > razorpayWebhookTolerance {
		return Event{}, ErrInvalidSignature
	}

	eventID := h.Get("X-Razorpay-Event-Id")
	if eventID == "" {
		eventID = payload.Event + ":" + payload.Payload.Payment.Entity.ID + payload.Payload.Subscription.Entity.ID + ":" + strconv.FormatInt(payload.CreatedAt, 10)
	}
	return normalizeRazorpay(payload, eventID, rawBody), nil
}

func (p *RazorpayProvider) ParseStored(rawBody []byte, eventID string) (Event, error) {
	var payload razorpayWebhookPayload
	if err := json.Unmarshal(rawBody, &payload); err != nil {
		return Event{}, fmt.Errorf("payments: razorpay decode stored payload: %w", err)
	}
	return normalizeRazorpay(payload, eventID, rawBody), nil
}

func normalizeRazorpay(payload razorpayWebhookPayload, eventID string, rawBody []byte) Event {
	if payload.Payload.Subscription.Entity.ID != "" {
		return normalizeRazorpaySubscription(payload, eventID, rawBody)
	}
	if payload.Payload.Payment.Entity.InvoiceID != "" && strings.HasPrefix(payload.Event, "payment.") && payload.Event != "payment.dispute.created" {
		return Event{ID: eventID, Type: payload.Event, Status: StatusIgnored, Raw: rawBody}
	}
	switch payload.Event {
	case "payment.captured":
		return Event{
			ID:          eventID,
			Type:        payload.Event,
			ProviderRef: payload.Payload.Payment.Entity.OrderID,
			PaymentRef:  payload.Payload.Payment.Entity.ID,
			Currency:    payload.Payload.Payment.Entity.Currency,
			Status:      StatusSucceeded,
			AmountCents: payload.Payload.Payment.Entity.Amount,
			Raw:         rawBody,
		}
	case "payment.failed":
		return Event{
			ID:          eventID,
			Type:        payload.Event,
			ProviderRef: payload.Payload.Payment.Entity.OrderID,
			PaymentRef:  payload.Payload.Payment.Entity.ID,
			Status:      StatusFailed,
			Raw:         rawBody,
		}
	case "refund.processed":
		r := payload.Payload.Refund.Entity
		return Event{ID: eventID, Type: payload.Event, PaymentRef: r.PaymentID, Currency: r.Currency,
			Status: StatusRefunded, AmountCents: r.Amount, Raw: rawBody}
	case "payment.dispute.created":
		return Event{ID: eventID, Type: payload.Event, PaymentRef: payload.Payload.Dispute.Entity.PaymentID,
			Status: StatusRefunded, Raw: rawBody}
	default:
		return Event{ID: eventID, Type: payload.Event, Status: StatusIgnored, Raw: rawBody}
	}
}

func verifyRazorpaySignature(rawBody []byte, signatureHex, secret string) bool {
	if signatureHex == "" {
		return false
	}
	sig, err := hex.DecodeString(signatureHex)
	if err != nil {
		return false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(rawBody)
	return hmac.Equal(mac.Sum(nil), sig)
}
