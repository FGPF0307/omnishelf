package model

import "time"

const (
	MovementIn           = "in"
	MovementAdjust       = "adjust"
	MovementSale         = "sale"
	MovementOrderConfirm = "order_confirm"

	PaymentCash     = "cash"
	PaymentQRIS     = "qris"
	PaymentTransfer = "transfer"

	OrderWaitingPayment      = "waiting_payment"
	OrderWaitingConfirmation = "waiting_confirmation"
	OrderReadyForPickup      = "ready_for_pickup"
	OrderCompleted           = "completed"
	OrderRejected            = "rejected"
	OrderCancelled           = "cancelled"
	OrderExpired             = "expired"
)

// StockMovement mencatat setiap perubahan stok fisik secara append-only.
type StockMovement struct {
	ID            int64     `json:"id"`
	ProductID     int64     `json:"product_id"`
	ProductName   string    `json:"product_name"`
	SKU           string    `json:"sku"`
	UserID        *int64    `json:"user_id,omitempty"`
	UserName      string    `json:"user_name,omitempty"`
	Type          string    `json:"type"`
	Delta         int       `json:"delta"`
	StockBefore   int       `json:"stock_before"`
	StockAfter    int       `json:"stock_after"`
	Note          string    `json:"note"`
	ReferenceType string    `json:"reference_type"`
	ReferenceID   *int64    `json:"reference_id,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
}

type StockInInput struct {
	ProductID int64  `json:"product_id"`
	Qty       int    `json:"qty"`
	Note      string `json:"note"`
}

type StockAdjustInput struct {
	ProductID int64  `json:"product_id"`
	NewStock  int    `json:"new_stock"`
	Note      string `json:"note"`
}

type StockMovementFilter struct {
	ProductID *int64
	Type      string
	Limit     int
}

// Sale dan SaleItem merepresentasikan transaksi kasir toko (POS).
type Sale struct {
	ID            int64      `json:"id"`
	InvoiceNumber string     `json:"invoice_number"`
	CashierID     int64      `json:"cashier_id"`
	CashierName   string     `json:"cashier_name,omitempty"`
	PaymentMethod string     `json:"payment_method"`
	TotalAmount   int64      `json:"total_amount"`
	PaidAmount    int64      `json:"paid_amount"`
	ChangeAmount  int64      `json:"change_amount"`
	Note          string     `json:"note"`
	Items         []SaleItem `json:"items"`
	CreatedAt     time.Time  `json:"created_at"`
}

type SaleItem struct {
	ID          int64  `json:"id"`
	SaleID      int64  `json:"sale_id"`
	ProductID   int64  `json:"product_id"`
	ProductName string `json:"product_name"`
	SKU         string `json:"sku"`
	UnitPrice   int64  `json:"unit_price"`
	Qty         int    `json:"qty"`
	Subtotal    int64  `json:"subtotal"`
}

type OrderItemInput struct {
	ProductID int64 `json:"product_id"`
	Qty       int   `json:"qty"`
}

type CreateSaleInput struct {
	PaymentMethod string           `json:"payment_method"`
	PaidAmount    int64            `json:"paid_amount"`
	Note          string           `json:"note"`
	Items         []OrderItemInput `json:"items"`
}

// Order, OrderItem, PaymentProof, dan PickupCode mengelola pesanan online hingga pengambilan.
type Order struct {
	ID            int64         `json:"id"`
	OrderNumber   string        `json:"order_number"`
	CustomerID    int64         `json:"customer_id"`
	CustomerName  string        `json:"customer_name,omitempty"`
	CustomerEmail string        `json:"customer_email,omitempty"`
	CustomerPhone string        `json:"customer_phone,omitempty"`
	Status        string        `json:"status"`
	TotalAmount   int64         `json:"total_amount"`
	Note          string        `json:"note"`
	RejectReason  string        `json:"reject_reason,omitempty"`
	PickupCode    string        `json:"pickup_code,omitempty"`
	PickupAt      *time.Time    `json:"pickup_redeemed_at,omitempty"`
	HasProof      bool          `json:"has_proof"`
	LatestProof   *PaymentProof `json:"latest_proof,omitempty"`
	Items         []OrderItem   `json:"items"`
	ExpiresAt     time.Time     `json:"expires_at"`
	ConfirmedAt   *time.Time    `json:"confirmed_at,omitempty"`
	CompletedAt   *time.Time    `json:"completed_at,omitempty"`
	CancelledAt   *time.Time    `json:"cancelled_at,omitempty"`
	CreatedAt     time.Time     `json:"created_at"`
	UpdatedAt     time.Time     `json:"updated_at"`
}

type OrderItem struct {
	ID          int64  `json:"id"`
	OrderID     int64  `json:"order_id"`
	ProductID   int64  `json:"product_id"`
	ProductName string `json:"product_name"`
	SKU         string `json:"sku"`
	UnitPrice   int64  `json:"unit_price"`
	Qty         int    `json:"qty"`
	Subtotal    int64  `json:"subtotal"`
}

type CreateOrderInput struct {
	Note  string           `json:"note"`
	Items []OrderItemInput `json:"items"`
}

type PaymentProof struct {
	ID           int64     `json:"id"`
	OrderID      int64     `json:"order_id"`
	FilePath     string    `json:"-"`
	OriginalName string    `json:"original_name"`
	MimeType     string    `json:"mime_type"`
	SizeBytes    int64     `json:"size_bytes"`
	SenderName   string    `json:"sender_name"`
	Note         string    `json:"note"`
	UploadedAt   time.Time `json:"uploaded_at"`
}

type OrderFilter struct {
	Status string
	Query  string
}

type RejectOrderInput struct {
	Reason string `json:"reason"`
}

type RedeemPickupInput struct {
	Code string `json:"code"`
}

type ReportSummary struct {
	TotalRevenue          int64 `json:"total_revenue"`
	POSRevenue            int64 `json:"pos_revenue"`
	OnlineRevenue         int64 `json:"online_revenue"`
	POSSalesCount         int   `json:"pos_sales_count"`
	OnlineOrdersCount     int   `json:"online_orders_count"`
	PendingConfirmations  int   `json:"pending_confirmations"`
	ReadyForPickupCount   int   `json:"ready_for_pickup_count"`
	ActiveProductsCount   int   `json:"active_products_count"`
	LowStockProductsCount int   `json:"low_stock_products_count"`
}

type DailySalesPoint struct {
	Date          string `json:"date"`
	POSRevenue    int64  `json:"pos_revenue"`
	OnlineRevenue int64  `json:"online_revenue"`
	TotalRevenue  int64  `json:"total_revenue"`
	Transactions  int    `json:"transactions"`
}

type TopProductReport struct {
	ProductID int64  `json:"product_id"`
	SKU       string `json:"sku"`
	Name      string `json:"name"`
	QtySold   int    `json:"qty_sold"`
	Revenue   int64  `json:"revenue"`
}

type CustomerSummary struct {
	ID          int64      `json:"id"`
	Name        string     `json:"name"`
	Email       string     `json:"email"`
	Phone       string     `json:"phone"`
	IsActive    bool       `json:"is_active"`
	LastLoginAt *time.Time `json:"last_login_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}

type ResetPasswordInput struct {
	NewPassword string `json:"new_password"`
}
