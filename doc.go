// Package saweraspay is an unofficial Go client for the Saweria donation platform.
//
// It wraps two endpoints from the Saweria backend used to accept payments:
//
//   - POST /donations/{username}/calculate_pg_amount — compute payment-gateway fee
//   - POST /donations/snap/{userID}                 — create a pending transaction
//
// It also provides a helper to parse Saweria's webhook callback payloads.
//
// # Basic usage
//
//	client := saweraspay.NewClient("johndoe", "595ace77-9e88-493b-acae-e9752b0cd829")
//
//	resp, err := client.GeneratePayment(ctx, saweraspay.GeneratePaymentRequest{
//	    Message:     "INV-12345",
//	    Amount:      5000,
//	    PaymentType: saweraspay.PaymentTypeQRIS,
//	    Customer: saweraspay.CustomerInfo{
//	        FirstName: "John",
//	        Email:     "john@example.com",
//	        Phone:     "081234567890",
//	    },
//	})
//
// # Important caveats
//
// This library targets Saweria's internal API and may break if Saweria changes
// their backend. Saweria does not sign webhook payloads, so the webhook receiver
// must be protected via a secret URL path, TLS, and ideally IP allowlisting.
package saweraspay
