package model

import "time"

const (
	OrderStatusCompleted = "COMPLETED"
	OrderStatusCancelled = "CANCELLED"
)

// Order represents a customer order stored in the orders table.
type Order struct {
	ID          int64       `gorm:"primaryKey;autoIncrement" json:"id"`
	OrderNumber string      `gorm:"type:varchar(40);not null;uniqueIndex" json:"order_number"`
	UserID      int64       `gorm:"not null;index" json:"user_id"`
	User        *User       `gorm:"foreignKey:UserID;references:ID" json:"user,omitempty"`
	Status      string      `gorm:"type:varchar(20);not null;index" json:"status"`
	TotalAmount int64       `gorm:"not null" json:"total_amount"`
	Items       []OrderItem `gorm:"foreignKey:OrderID;references:ID" json:"items,omitempty"`
	CreatedAt   time.Time   `gorm:"not null;index" json:"created_at"`
	UpdatedAt   time.Time   `gorm:"not null" json:"updated_at"`
	CancelledAt *time.Time  `json:"cancelled_at,omitempty"`
}

// TableName returns the database table name for Order.
func (Order) TableName() string {
	return "orders"
}

// OrderItem represents a snapshot line item belonging to an Order.
type OrderItem struct {
	ID          int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	OrderID     int64     `gorm:"not null;index" json:"order_id"`
	ProductID   int64     `gorm:"not null;index" json:"product_id"`
	Product     *Product  `gorm:"foreignKey:ProductID;references:ID" json:"product,omitempty"`
	ProductName string    `gorm:"type:varchar(150);not null" json:"product_name"`
	UnitPrice   int64     `gorm:"not null" json:"unit_price"`
	Quantity    int       `gorm:"not null" json:"quantity"`
	Subtotal    int64     `gorm:"not null" json:"subtotal"`
	CreatedAt   time.Time `gorm:"not null" json:"created_at"`
}

// TableName returns the database table name for OrderItem.
func (OrderItem) TableName() string {
	return "order_items"
}
