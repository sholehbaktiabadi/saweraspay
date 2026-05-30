package saweraspay

import "context"

// GeneratePaymentRequest is the input to GeneratePayment.
type GeneratePaymentRequest struct {
	Message     string       // your reference ID — echoed back in the webhook
	Amount      int          // donation amount in IDR (must be > 0)
	PaymentType PaymentType  // qris, gopay, or dana
	Customer    CustomerInfo // donor info (first_name and email required)
}

// Validate checks the request fields. It is called automatically by GeneratePayment.
func (r GeneratePaymentRequest) Validate() error {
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

// Donator is the donor info echoed back from Saweria.
type Donator struct {
	FirstName string `json:"first_name"`
	Email     string `json:"email"`
	Phone     string `json:"phone"`
}

// PaymentEtc holds the auxiliary fields Saweria returns inside `etc`.
type PaymentEtc struct {
	AmountToDisplay      int    `json:"amount_to_display"`      // original donation amount before fees
	TransactionFeePolicy string `json:"transaction_fee_policy"` // "TIPPER" means donor pays the fees
}

// DanaAction is one entry in the DANA actions array, exposing both WEB and MOBILE URLs.
type DanaAction struct {
	Action  string `json:"action"`
	Method  string `json:"method"`
	URL     string `json:"url"`
	URLType string `json:"url_type"`
}

// GeneratePaymentResponse is the pending donation as returned by Saweria.
// The payment instrument depends on PaymentType:
//
//   - PaymentTypeQRIS:  QRString (EMV QRIS payload to render as a QR code)
//   - PaymentTypeGoPay: RedirectURL (Midtrans Snap)
//   - PaymentTypeDana:  RedirectURL and Actions (separate WEB + MOBILE URLs)
type GeneratePaymentResponse struct {
	ID          string      `json:"id"`           // Saweria transaction UUID
	UserID      string      `json:"user_id"`      // recipient account UUID
	Message     string      `json:"message"`      // echoes the request Message (your reference ID)
	Status      string      `json:"status"`       // "PENDING" on creation
	Type        string      `json:"type"`         // "donation"
	PaymentType PaymentType `json:"payment_type"` // echo of request payment_type
	Amount      int         `json:"amount"`       // total to pay (incl. fees)
	AmountRaw   int         `json:"amount_raw"`
	Currency    string      `json:"currency"`
	CreatedAt   string      `json:"created_at"`
	Donator     Donator     `json:"donator"`
	DonatorID   *string     `json:"donator_id"`
	Etc         PaymentEtc  `json:"etc"`

	// QRIS only.
	QRString string `json:"qr_string,omitempty"`

	// GoPay and DANA.
	RedirectURL string `json:"redirect_url,omitempty"`

	// DANA only.
	Actions []DanaAction `json:"actions,omitempty"`
}

type generateBody struct {
	Agree        bool         `json:"agree"`
	NotUnderage  bool         `json:"notUnderage"`
	Message      string       `json:"message"`
	Amount       int          `json:"amount"`
	PaymentType  PaymentType  `json:"payment_type"`
	Vote         string       `json:"vote"`
	Currency     string       `json:"currency"`
	CustomerInfo CustomerInfo `json:"customer_info"`
}

type generateEnvelope struct {
	Data GeneratePaymentResponse `json:"data"`
}

// GeneratePayment creates a pending donation transaction and returns the payment instrument.
// It calls POST /donations/snap/{userID}.
//
// Persist resp.ID alongside your reference ID (req.Message) so the webhook handler can
// reconcile incoming notifications back to the originating order.
func (c *Client) GeneratePayment(ctx context.Context, req GeneratePaymentRequest) (*GeneratePaymentResponse, error) {
	if err := c.checkConfigured(); err != nil {
		return nil, err
	}
	if err := req.Validate(); err != nil {
		return nil, err
	}

	body := generateBody{
		Agree:        true,
		NotUnderage:  true,
		Message:      req.Message,
		Amount:       req.Amount,
		PaymentType:  req.PaymentType,
		Currency:     "IDR",
		CustomerInfo: req.Customer,
	}

	var resp generateEnvelope
	if err := c.postJSON(ctx, "/donations/snap/"+c.userID, body, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}
