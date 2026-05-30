package saweraspay_test

import (
	"strings"
	"testing"

	"github.com/sholehbaktiabadi/saweraspay"
)

const qrisWebhookBody = `{
  "version": "2022.01",
  "created_at": "2026-05-30T15:29:04.713937+07:00",
  "id": "5c2a37a0-9b2f-4143-9388-f2b179f23b69",
  "type": "donation",
  "amount_raw": 1008,
  "cut": -58,
  "donator_name": "John Doe",
  "donator_email": "mail@mailslurp.com",
  "donator_is_user": false,
  "message": "INV-1090099",
  "etc": {
    "qr_string": "00020101021226650013CO.XENDIT.WWW",
    "amount_to_display": 1000,
    "transaction_fee_policy": "TIPPER"
  }
}`

const ewalletWebhookBody = `{
  "version": "2022.01",
  "created_at": "2026-05-30T15:29:04.713937+07:00",
  "id": "c123e7d0-35cb-47df-a162-bb57113a8440",
  "type": "donation",
  "amount_raw": 1021,
  "cut": -71,
  "donator_name": "John Doe",
  "donator_email": "mail@mailslurp.com",
  "donator_is_user": false,
  "message": "INV-1090099",
  "etc": {
    "amount_to_display": 1000,
    "transaction_fee_policy": "TIPPER"
  }
}`

func TestParseWebhook_QRIS(t *testing.T) {
	p, err := saweraspay.ParseWebhook(strings.NewReader(qrisWebhookBody))
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if p.Message != "INV-1090099" {
		t.Errorf("message = %q", p.Message)
	}
	if p.AmountRaw != 1008 || p.Cut != -58 {
		t.Errorf("amount/cut wrong: %+v", p)
	}
	if p.PaymentMethod() != "qris" {
		t.Errorf("method = %q, want qris", p.PaymentMethod())
	}
}

func TestParseWebhook_Ewallet(t *testing.T) {
	p, err := saweraspay.ParseWebhook(strings.NewReader(ewalletWebhookBody))
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if p.PaymentMethod() != "unknown" {
		t.Errorf("method = %q, want unknown", p.PaymentMethod())
	}
}

func TestParseWebhook_MissingID(t *testing.T) {
	_, err := saweraspay.ParseWebhook(strings.NewReader(`{"message":"X"}`))
	if err == nil {
		t.Fatal("expected error for missing id")
	}
}

func TestParseWebhook_MissingMessage(t *testing.T) {
	_, err := saweraspay.ParseWebhook(strings.NewReader(`{"id":"X"}`))
	if err == nil {
		t.Fatal("expected error for missing message")
	}
}

func TestParseWebhook_InvalidJSON(t *testing.T) {
	_, err := saweraspay.ParseWebhook(strings.NewReader(`{`))
	if err == nil {
		t.Fatal("expected error for invalid json")
	}
}
