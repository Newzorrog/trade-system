package models

import "time"

type ExportSalesContract struct {
	ID            int       `json:"id" gorm:"primaryKey;autoIncrement"`
	ContractNo    string    `json:"contract_no" gorm:"unique;size:100;not null"`
	CustomerID    *int      `json:"customer_id"`
	CustomerName  string    `json:"customer_name" gorm:"size:200"`
	Currency      string    `json:"currency" gorm:"size:10;default:CNY"`
	TradeTerms    string    `json:"trade_terms" gorm:"size:100"`
	PaymentMethod string    `json:"payment_method" gorm:"size:100"`
	TotalAmount   float64   `json:"total_amount" gorm:"type:decimal(15,2);default:0"`
	DeliveryDate  *time.Time `json:"delivery_date"`
	Status        string    `json:"status" gorm:"size:20;default:draft"`
	Products      string    `json:"products" gorm:"type:json"`
	Attachments   string    `json:"attachments" gorm:"type:json"`
	ChangeReason  string    `json:"change_reason" gorm:"type:text"`
	AdjustmentLogs string   `json:"adjustment_logs" gorm:"type:json"`
	CreatedBy     string    `json:"created_by" gorm:"size:100"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (ExportSalesContract) TableName() string {
	return "export_sales_contracts"
}

type AgencyExportAgreement struct {
	ID           int       `json:"id" gorm:"primaryKey;autoIncrement"`
	AgreementNo  string    `json:"agreement_no" gorm:"unique;size:100;not null"`
	CustomerID   *int      `json:"customer_id"`
	CustomerName string    `json:"customer_name" gorm:"size:200"`
	AgencyID     *int      `json:"agency_id"`
	AgencyName   string    `json:"agency_name" gorm:"size:200"`
	ServiceType  string    `json:"service_type" gorm:"size:100"`
	FeeRate      float64   `json:"fee_rate" gorm:"type:decimal(5,2);default:0"`
	Currency     string    `json:"currency" gorm:"size:10;default:CNY"`
	TotalAmount  float64   `json:"total_amount" gorm:"type:decimal(15,2);default:0"`
	Status       string    `json:"status" gorm:"size:20;default:draft"`
	Terms        string    `json:"terms" gorm:"type:json"`
	Attachments  string    `json:"attachments" gorm:"type:json"`
	CreatedBy    string    `json:"created_by" gorm:"size:100"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (AgencyExportAgreement) TableName() string {
	return "agency_export_agreements"
}

type PurchaseContract struct {
	ID           int        `json:"id" gorm:"primaryKey;autoIncrement"`
	ContractNo   string     `json:"contract_no" gorm:"unique;size:100;not null"`
	SupplierID   *int       `json:"supplier_id"`
	SupplierName string     `json:"supplier_name" gorm:"size:200"`
	FactoryID    *int       `json:"factory_id"`
	FactoryName  string     `json:"factory_name" gorm:"size:200"`
	Currency     string     `json:"currency" gorm:"size:10;default:CNY"`
	TotalAmount  float64    `json:"total_amount" gorm:"type:decimal(15,2);default:0"`
	DeliveryDate *time.Time `json:"delivery_date"`
	Status       string     `json:"status" gorm:"size:20;default:draft"`
	Items        string     `json:"items" gorm:"type:json"`
	CreatedBy    string     `json:"created_by" gorm:"size:100"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

func (PurchaseContract) TableName() string {
	return "purchase_contracts"
}

type FreightForwarderAgreement struct {
	ID               int       `json:"id" gorm:"primaryKey;autoIncrement"`
	AgreementNo      string    `json:"agreement_no" gorm:"unique;size:100;not null"`
	ForwarderID      *int      `json:"forwarder_id"`
	ForwarderName    string    `json:"forwarder_name" gorm:"size:200"`
	ServiceScope     string    `json:"service_scope" gorm:"type:text"`
	FeeItems         string    `json:"fee_items" gorm:"type:json"`
	ValidityPeriod   string    `json:"validity_period" gorm:"size:100"`
	SettlementMethod string    `json:"settlement_method" gorm:"size:100"`
	SettlementPeriod *int      `json:"settlement_period"`
	Status           string    `json:"status" gorm:"size:20;default:draft"`
	CreatedBy        string    `json:"created_by" gorm:"size:100"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

func (FreightForwarderAgreement) TableName() string {
	return "freight_forwarder_agreements"
}
