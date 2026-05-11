package models

import "time"

type Order struct {
	ID           int       `json:"id" gorm:"primaryKey;autoIncrement"`
	OrderNo      string    `json:"order_no" gorm:"unique;size:100;not null"`
	ContractID   *int      `json:"contract_id"`
	ContractType string    `json:"contract_type" gorm:"size:50"`
	CustomerID   *int      `json:"customer_id"`
	CustomerName string    `json:"customer_name" gorm:"size:200"`
	TotalAmount  float64   `json:"total_amount" gorm:"type:decimal(15,2);default:0"`
	Currency     string    `json:"currency" gorm:"size:10;default:CNY"`
	Status       string    `json:"status" gorm:"size:20;default:Draft"`
	Products     string    `json:"products" gorm:"type:json"`
	Tracking     string    `json:"tracking" gorm:"type:json"`
	CreatedBy    string    `json:"created_by" gorm:"size:100"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (Order) TableName() string {
	return "orders"
}

type OrderTracking struct {
	ID        int       `json:"id" gorm:"primaryKey;autoIncrement"`
	OrderID   int       `json:"order_id" gorm:"not null"`
	Status    string    `json:"status" gorm:"size:50"`
	Remark    string    `json:"remark" gorm:"type:text"`
	Operator  string    `json:"operator" gorm:"size:100"`
	CreatedAt time.Time `json:"created_at"`
}

func (OrderTracking) TableName() string {
	return "order_tracking"
}

type OrderException struct {
	ID         int        `json:"id" gorm:"primaryKey;autoIncrement"`
	OrderID    int        `json:"order_id" gorm:"not null"`
	Type       string     `json:"type" gorm:"size:50"`
	Description string    `json:"description" gorm:"type:text"`
	Severity   string     `json:"severity" gorm:"size:20;default:medium"`
	Status     string     `json:"status" gorm:"size:20;default:unresolved"`
	ResolvedAt *time.Time `json:"resolved_at"`
	Handler    string     `json:"handler" gorm:"size:100"`
	CreatedAt  time.Time  `json:"created_at"`
}

func (OrderException) TableName() string {
	return "order_exceptions"
}

type PurchaseApplication struct {
	ID            int       `json:"id" gorm:"primaryKey;autoIncrement"`
	ApplicationNo string    `json:"application_no" gorm:"unique;size:100;not null"`
	OrderNo       string    `json:"order_no" gorm:"size:100"`
	ProductName   string    `json:"product_name" gorm:"size:200"`
	Quantity      int       `json:"quantity" gorm:"default:0"`
	Status        string    `json:"status" gorm:"size:20;default:draft"`
	Remark        string    `json:"remark" gorm:"type:text"`
	CreatedBy     string    `json:"created_by" gorm:"size:100"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (PurchaseApplication) TableName() string {
	return "purchase_applications"
}
