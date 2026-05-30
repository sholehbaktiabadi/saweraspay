package saweraspay

import (
	"encoding/json"
	"fmt"
	"io"
)

// WebhookPayload is the body Saweria POSTs to your callback URL on successful payment.
//
// Saweria does NOT include a signature header. Treat this payload as untrusted input:
// authenticate the request via a secret URL path, IP allowlist, or both. See package docs.
type WebhookPayload struct {
	Version       string     `json:"version"`
	CreatedAt     string     `json:"created_at"`
	ID            string     `json:"id"`              // Saweria transaction UUID (matches GeneratePaymentResponse.ID)
	Type          string     `json:"type"`            // "donation"
	AmountRaw     int        `json:"amount_raw"`      // total amount paid by donor
	Cut           int        `json:"cut"`             // Saweria's deduction (negative)
	DonatorName   string     `json:"donator_name"`
	DonatorEmail  string     `json:"donator_email"`
	DonatorIsUser bool       `json:"donator_is_user"`
	Message       string     `json:"message"` // your reference ID, echoed from the generate request
	Etc           WebhookEtc `json:"etc"`
}

// WebhookEtc holds the auxiliary fields nested under `etc`.
type WebhookEtc struct {
	QRString             string `json:"qr_string,omitempty"`
	AmountToDisplay      int    `json:"amount_to_display"`
	TransactionFeePolicy string `json:"transaction_fee_policy"`
}

// PaymentMethod returns a best-effort guess of which method was used.
// Saweria's webhook payload does not include payment_type, so only QRIS is detectable
// (via the presence of qr_string). For GoPay/DANA this returns "unknown" — to reliably
// know the method, persist the payment_type when calling GeneratePayment and look it up
// by Message (your reference ID) when the webhook fires.
func (w *WebhookPayload) PaymentMethod() string {
	if w.Etc.QRString != "" {
		return string(PaymentTypeQRIS)
	}
	return "unknown"
}

// ParseWebhook decodes a webhook payload from r (typically the request body).
// It returns an error if the body is not valid JSON or is missing required fields.
func ParseWebhook(r io.Reader) (*WebhookPayload, error) {
	var p WebhookPayload
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields() // be strict so unexpected schema changes surface as errors
	if err := dec.Decode(&p); err != nil {
		return nil, fmt.Errorf("saweraspay: decode webhook: %w", err)
	}
	if p.ID == "" {
		return nil, fmt.Errorf("saweraspay: webhook missing id")
	}
	if p.Message == "" {
		return nil, fmt.Errorf("saweraspay: webhook missing message")
	}
	return &p, nil
}
