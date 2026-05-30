package saweraspay

// PaymentType identifies the payment instrument requested from Saweria.
type PaymentType string

const (
	PaymentTypeQRIS  PaymentType = "qris"
	PaymentTypeGoPay PaymentType = "gopay"
	PaymentTypeDana  PaymentType = "dana"
)

// IsValid reports whether p is one of the supported payment types.
func (p PaymentType) IsValid() bool {
	switch p {
	case PaymentTypeQRIS, PaymentTypeGoPay, PaymentTypeDana:
		return true
	}
	return false
}

// CustomerInfo holds donor contact details required by Saweria.
type CustomerInfo struct {
	FirstName string `json:"first_name"`
	Email     string `json:"email"`
	Phone     string `json:"phone"`
}
