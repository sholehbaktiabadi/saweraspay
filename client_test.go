package saweraspay_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/sholehbaktiabadi/saweraspay"
)

const (
	testUsername = "johndoe"
	testUserID   = "595ace77-9e88-493b-acae-e9752b0cd829"
)

func validCustomer() saweraspay.CustomerInfo {
	return saweraspay.CustomerInfo{
		FirstName: "John Doe",
		Email:     "mail@mailslurp.com",
		Phone:     "081234567890",
	}
}

func newTestServer(t *testing.T, wantPath string, status int, body string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != wantPath {
			t.Errorf("path = %s, want %s", r.URL.Path, wantPath)
		}
		if ct := r.Header.Get("Content-Type"); ct != "application/json" {
			t.Errorf("content-type = %s, want application/json", ct)
		}
		// Drain to validate JSON is sent.
		raw, _ := io.ReadAll(r.Body)
		var any map[string]any
		if err := json.Unmarshal(raw, &any); err != nil {
			t.Errorf("request body not valid json: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}))
}

func TestCalculatePayment_Success(t *testing.T) {
	srv := newTestServer(t,
		"/donations/"+testUsername+"/calculate_pg_amount",
		200,
		`{"data":{"amount_to_pay":5036,"pg_fee":36,"platform_fee":0}}`,
	)
	defer srv.Close()

	c := saweraspay.NewClient(testUsername, testUserID, saweraspay.WithBaseURL(srv.URL))
	resp, err := c.CalculatePayment(context.Background(), saweraspay.CalculatePaymentRequest{
		Message: "INV-1", Amount: 5000, PaymentType: saweraspay.PaymentTypeQRIS, Customer: validCustomer(),
	})
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if resp.AmountToPay != 5036 || resp.PgFee != 36 || resp.PlatformFee != 0 {
		t.Errorf("unexpected response: %+v", resp)
	}
}

func TestCalculatePayment_APIError(t *testing.T) {
	srv := newTestServer(t,
		"/donations/"+testUsername+"/calculate_pg_amount",
		500, `{"error":"boom"}`)
	defer srv.Close()

	c := saweraspay.NewClient(testUsername, testUserID, saweraspay.WithBaseURL(srv.URL))
	_, err := c.CalculatePayment(context.Background(), saweraspay.CalculatePaymentRequest{
		Message: "INV-1", Amount: 5000, PaymentType: saweraspay.PaymentTypeQRIS, Customer: validCustomer(),
	})
	var apiErr *saweraspay.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("err = %v, want *APIError", err)
	}
	if apiErr.StatusCode != 500 {
		t.Errorf("status = %d, want 500", apiErr.StatusCode)
	}
}

func TestGeneratePayment_QRIS(t *testing.T) {
	srv := newTestServer(t,
		"/donations/snap/"+testUserID,
		200,
		`{"data":{"id":"tx-1","user_id":"`+testUserID+`","message":"INV-1","status":"PENDING","type":"donation","payment_type":"qris","amount":5036,"amount_raw":5036,"currency":"IDR","created_at":"X","donator":{"first_name":"a","email":"a@b","phone":"1"},"donator_id":null,"etc":{"amount_to_display":5000,"transaction_fee_policy":"TIPPER"},"qr_string":"QR123"}}`,
	)
	defer srv.Close()

	c := saweraspay.NewClient(testUsername, testUserID, saweraspay.WithBaseURL(srv.URL))
	resp, err := c.GeneratePayment(context.Background(), saweraspay.GeneratePaymentRequest{
		Message: "INV-1", Amount: 5000, PaymentType: saweraspay.PaymentTypeQRIS, Customer: validCustomer(),
	})
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if resp.QRString != "QR123" {
		t.Errorf("qr_string = %q, want QR123", resp.QRString)
	}
	if resp.RedirectURL != "" || len(resp.Actions) != 0 {
		t.Errorf("qris response should not have redirect_url or actions: %+v", resp)
	}
}

func TestGeneratePayment_GoPay(t *testing.T) {
	srv := newTestServer(t, "/donations/snap/"+testUserID, 200,
		`{"data":{"id":"tx-1","user_id":"`+testUserID+`","message":"INV-1","status":"PENDING","type":"donation","payment_type":"gopay","amount":5103,"amount_raw":5103,"currency":"IDR","created_at":"X","donator":{"first_name":"a","email":"a@b","phone":"1"},"donator_id":null,"etc":{"amount_to_display":5000,"transaction_fee_policy":"TIPPER"},"redirect_url":"https://midtrans/x"}}`,
	)
	defer srv.Close()

	c := saweraspay.NewClient(testUsername, testUserID, saweraspay.WithBaseURL(srv.URL))
	resp, err := c.GeneratePayment(context.Background(), saweraspay.GeneratePaymentRequest{
		Message: "INV-1", Amount: 5000, PaymentType: saweraspay.PaymentTypeGoPay, Customer: validCustomer(),
	})
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if !strings.HasPrefix(resp.RedirectURL, "https://midtrans/") {
		t.Errorf("redirect_url = %q", resp.RedirectURL)
	}
	if resp.QRString != "" {
		t.Errorf("gopay response should not have qr_string")
	}
}

func TestGeneratePayment_DANA(t *testing.T) {
	srv := newTestServer(t, "/donations/snap/"+testUserID, 200,
		`{"data":{"id":"tx-1","user_id":"`+testUserID+`","message":"INV-1","status":"PENDING","type":"donation","payment_type":"dana","amount":5085,"amount_raw":5085,"currency":"IDR","created_at":"X","donator":{"first_name":"a","email":"a@b","phone":"1"},"donator_id":null,"etc":{"amount_to_display":5000,"transaction_fee_policy":"TIPPER"},"redirect_url":"https://dana/x","actions":[{"action":"AUTH","method":"GET","url":"https://dana/web","url_type":"WEB"},{"action":"AUTH","method":"GET","url":"https://dana/m","url_type":"MOBILE"}]}}`,
	)
	defer srv.Close()

	c := saweraspay.NewClient(testUsername, testUserID, saweraspay.WithBaseURL(srv.URL))
	resp, err := c.GeneratePayment(context.Background(), saweraspay.GeneratePaymentRequest{
		Message: "INV-1", Amount: 5000, PaymentType: saweraspay.PaymentTypeDana, Customer: validCustomer(),
	})
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if len(resp.Actions) != 2 {
		t.Errorf("actions len = %d, want 2", len(resp.Actions))
	}
	if resp.Actions[0].URLType != "WEB" || resp.Actions[1].URLType != "MOBILE" {
		t.Errorf("dana actions url_types unexpected: %+v", resp.Actions)
	}
}

func TestRequestValidation(t *testing.T) {
	tests := []struct {
		name string
		req  saweraspay.CalculatePaymentRequest
		want error
	}{
		{"empty message", saweraspay.CalculatePaymentRequest{Amount: 5000, PaymentType: saweraspay.PaymentTypeQRIS, Customer: validCustomer()}, saweraspay.ErrEmptyMessage},
		{"zero amount", saweraspay.CalculatePaymentRequest{Message: "M", Amount: 0, PaymentType: saweraspay.PaymentTypeQRIS, Customer: validCustomer()}, saweraspay.ErrInvalidAmount},
		{"bad type", saweraspay.CalculatePaymentRequest{Message: "M", Amount: 5000, PaymentType: "bca", Customer: validCustomer()}, saweraspay.ErrInvalidPayment},
		{"no first name", saweraspay.CalculatePaymentRequest{Message: "M", Amount: 5000, PaymentType: saweraspay.PaymentTypeQRIS, Customer: saweraspay.CustomerInfo{Email: "a@b"}}, saweraspay.ErrEmptyFirstName},
		{"no email", saweraspay.CalculatePaymentRequest{Message: "M", Amount: 5000, PaymentType: saweraspay.PaymentTypeQRIS, Customer: saweraspay.CustomerInfo{FirstName: "a"}}, saweraspay.ErrEmptyEmail},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.req.Validate(); !errors.Is(err, tt.want) {
				t.Errorf("err = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestClient_MissingConfig(t *testing.T) {
	c := saweraspay.NewClient("", "")
	_, err := c.CalculatePayment(context.Background(), saweraspay.CalculatePaymentRequest{
		Message: "M", Amount: 1, PaymentType: saweraspay.PaymentTypeQRIS, Customer: validCustomer(),
	})
	if !errors.Is(err, saweraspay.ErrMissingUsername) {
		t.Errorf("err = %v, want ErrMissingUsername", err)
	}
}
