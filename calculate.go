package saweraspay

import "context"

// CalculatePaymentRequest is the input to CalculatePayment.
type CalculatePaymentRequest struct {
	Message     string       // your reference ID — echoed back in the webhook
	Amount      int          // donation amount in IDR (must be > 0)
	PaymentType PaymentType  // qris, gopay, or dana
	Customer    CustomerInfo // donor info (first_name and email required)
}

// Validate checks the request fields. It is called automatically by CalculatePayment.
func (r CalculatePaymentRequest) Validate() error {
	if r.Message == "" {
		return ErrEmptyMessage
	}
	if r.Amount <= 0 {
		return ErrInvalidAmount
	}
	if !r.PaymentType.IsValid() {
		return ErrInvalidPayment
	}
	return validateCustomer(r.Customer)
}

// CalculatePaymentResponse is the fee breakdown returned by Saweria.
type CalculatePaymentResponse struct {
	AmountToPay int `json:"amount_to_pay"` // total donor will be charged (amount + pg_fee + platform_fee)
	PgFee       int `json:"pg_fee"`        // payment-gateway fee in IDR
	PlatformFee int `json:"platform_fee"`  // Saweria platform fee in IDR
}

type calculateBody struct {
	Agree            bool         `json:"agree"`
	NotUnderage      bool         `json:"notUnderage"`
	Message          string       `json:"message"`
	Amount           int          `json:"amount"`
	PaymentType      PaymentType  `json:"payment_type"`
	Vote             string       `json:"vote"`
	Giphy            any          `json:"giphy"`
	YT               string       `json:"yt"`
	YTStart          int          `json:"ytStart"`
	MediaType        any          `json:"mediaType"`
	ImageGuess       any          `json:"image_guess"`
	ImageGuessAnswer string       `json:"image_guess_answer"`
	AmountToPay      string       `json:"amountToPay"`
	Currency         string       `json:"currency"`
	PgFee            string       `json:"pgFee"`
	PlatformFee      string       `json:"platformFee"`
	CustomerInfo     CustomerInfo `json:"customer_info"`
}

type calculateEnvelope struct {
	Data CalculatePaymentResponse `json:"data"`
}

// CalculatePayment returns the payment-gateway fee and total amount for the given request.
// It calls POST /donations/{username}/calculate_pg_amount.
//
// Use this to display the final amount-to-pay to the donor before they confirm.
func (c *Client) CalculatePayment(ctx context.Context, req CalculatePaymentRequest) (*CalculatePaymentResponse, error) {
	if err := c.checkConfigured(); err != nil {
		return nil, err
	}
	if err := req.Validate(); err != nil {
		return nil, err
	}

	body := calculateBody{
		Agree:        true,
		NotUnderage:  true,
		Message:      req.Message,
		Amount:       req.Amount,
		PaymentType:  req.PaymentType,
		Currency:     "IDR",
		CustomerInfo: req.Customer,
	}

	var resp calculateEnvelope
	if err := c.postJSON(ctx, "/donations/"+c.username+"/calculate_pg_amount", body, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}
