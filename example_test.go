package saweraspay_test

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/sholehbaktiabadi/saweraspay"
)

func ExampleClient_CalculatePayment() {
	c := saweraspay.NewClient("johndoe", "595ace77-9e88-493b-acae-e9752b0cd829")

	resp, err := c.CalculatePayment(context.Background(), saweraspay.CalculatePaymentRequest{
		Message:     "INV-12345",
		Amount:      5000,
		PaymentType: saweraspay.PaymentTypeQRIS,
		Customer: saweraspay.CustomerInfo{
			FirstName: "John",
			Email:     "john@example.com",
			Phone:     "081234567890",
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("amount_to_pay=%d pg_fee=%d\n", resp.AmountToPay, resp.PgFee)
}

func ExampleClient_GeneratePayment_qris() {
	c := saweraspay.NewClient("johndoe", "595ace77-9e88-493b-acae-e9752b0cd829")

	resp, err := c.GeneratePayment(context.Background(), saweraspay.GeneratePaymentRequest{
		Message:     "INV-12345",
		Amount:      5000,
		PaymentType: saweraspay.PaymentTypeQRIS,
		Customer: saweraspay.CustomerInfo{
			FirstName: "John", Email: "john@example.com", Phone: "081234567890",
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	// Render resp.QRString into a QR image and show it to the donor.
	fmt.Println(resp.Status, resp.QRString[:20])
}

func ExampleClient_GeneratePayment_dana() {
	c := saweraspay.NewClient("johndoe", "595ace77-9e88-493b-acae-e9752b0cd829")

	resp, _ := c.GeneratePayment(context.Background(), saweraspay.GeneratePaymentRequest{
		Message:     "INV-12345",
		Amount:      5000,
		PaymentType: saweraspay.PaymentTypeDana,
		Customer:    saweraspay.CustomerInfo{FirstName: "John", Email: "j@e.com"},
	})
	// For mobile clients, prefer the MOBILE action URL; otherwise use RedirectURL.
	for _, a := range resp.Actions {
		if a.URLType == "MOBILE" {
			fmt.Println(a.URL)
			break
		}
	}
}

func ExampleParseWebhook() {
	body := strings.NewReader(`{"id":"tx-1","message":"INV-12345","amount_raw":5036,"cut":-36,"etc":{"qr_string":"X","amount_to_display":5000,"transaction_fee_policy":"TIPPER"}}`)
	p, err := saweraspay.ParseWebhook(body)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("ref=%s amount=%d method=%s\n", p.Message, p.AmountRaw, p.PaymentMethod())
	// Output: ref=INV-12345 amount=5036 method=qris
}
