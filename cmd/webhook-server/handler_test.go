package main

import (
	"bytes"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const validBody = `{"version":"2022.01","id":"tx-1","type":"donation","amount_raw":5036,"cut":-36,"donator_name":"a","donator_email":"a@b","donator_is_user":false,"message":"INV-1","etc":{"qr_string":"X","amount_to_display":5000,"transaction_fee_policy":"TIPPER"}}`

func newH() *handler {
	return newHandler(slog.New(slog.NewTextHandler(io.Discard, nil)), 65536)
}

func TestHandleWebhook_OK(t *testing.T) {
	h := newH()
	req := httptest.NewRequest(http.MethodPost, "/webhook", strings.NewReader(validBody))
	rr := httptest.NewRecorder()
	h.handleWebhook(rr, req)
	if rr.Code != http.StatusOK {
		t.Errorf("code = %d, want 200; body=%s", rr.Code, rr.Body.String())
	}
}

func TestHandleWebhook_Duplicate(t *testing.T) {
	h := newH()
	for i := range 2 {
		req := httptest.NewRequest(http.MethodPost, "/webhook", strings.NewReader(validBody))
		rr := httptest.NewRecorder()
		h.handleWebhook(rr, req)
		if rr.Code != http.StatusOK {
			t.Fatalf("call %d code = %d", i, rr.Code)
		}
	}
}

func TestHandleWebhook_InvalidJSON(t *testing.T) {
	h := newH()
	req := httptest.NewRequest(http.MethodPost, "/webhook", strings.NewReader(`{`))
	rr := httptest.NewRecorder()
	h.handleWebhook(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Errorf("code = %d, want 400", rr.Code)
	}
}

func TestHandleWebhook_BodyTooLarge(t *testing.T) {
	h := newHandler(slog.New(slog.NewTextHandler(io.Discard, nil)), 10)
	big := bytes.Repeat([]byte("x"), 100)
	req := httptest.NewRequest(http.MethodPost, "/webhook", bytes.NewReader(big))
	rr := httptest.NewRecorder()
	h.handleWebhook(rr, req)
	if rr.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("code = %d, want 413", rr.Code)
	}
}
