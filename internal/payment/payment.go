package payment

type (
	ProcessPaymentRequest struct{}
	ProcessPaymentCommand struct{}
	ProcessPaymentQuery   struct{}
	PaymentListRequest    struct{}
	PaymentListCommand    struct{}
	PaymentListQuery      struct{}
	CreatePaymentCommand  struct {
		UserID  int64
		OrderID int64
	}
)
