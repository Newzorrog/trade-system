package models

import "time"

type FinanceCollection struct {
	ID            int       `json:"id" gorm:"primaryKey;autoIncrement"`
	OrderID       *int      `json:"order_id"`
	Amount        float64   `json:"amount" gorm:"type:decimal(15,2);default:0"`
	Currency      string    `json:"currency" gorm:"size:10;default:CNY"`
	PaymentMethod string    `json:"payment_method" gorm:"size:50"`
	CollectionDate *time.Time `json:"collection_date"`
	Status        string    `json:"status" gorm:"size:20;default:pending"`
	Remarks       string    `json:"remarks" gorm:"type:text"`
	CreatedBy     string    `json:"created_by" gorm:"size:100"`
	CreatedAt     time.Time `json:"created_at"`
}

func (FinanceCollection) TableName() string {
	return "finance_collections"
}

type FinancePayment struct {
	ID            int        `json:"id" gorm:"primaryKey;autoIncrement"`
	OrderID       *int       `json:"order_id"`
	SupplierID    *int       `json:"supplier_id"`
	Amount        float64    `json:"amount" gorm:"type:decimal(15,2);default:0"`
	Currency      string     `json:"currency" gorm:"size:10;default:CNY"`
	PaymentMethod string     `json:"payment_method" gorm:"size:50"`
	PaymentDate   *time.Time `json:"payment_date"`
	Status        string     `json:"status" gorm:"size:20;default:pending_payment"`
	Applicant     string     `json:"applicant" gorm:"size:100"`
	Approver      string     `json:"approver" gorm:"size:100"`
	CreatedAt     time.Time  `json:"created_at"`
}

func (FinancePayment) TableName() string {
	return "finance_payments"
}

type FinanceInvoice struct {
	ID          int        `json:"id" gorm:"primaryKey;autoIncrement"`
	OrderID     *int       `json:"order_id"`
	Type        string     `json:"type" gorm:"size:50"`
	InvoiceNo   string     `json:"invoice_no" gorm:"size:100"`
	Amount      float64    `json:"amount" gorm:"type:decimal(15,2);default:0"`
	Currency    string     `json:"currency" gorm:"size:10;default:CNY"`
	Status      string     `json:"status" gorm:"size:20;default:pending_issue"`
	IssuedDate  *time.Time `json:"issued_date"`
	Applicant   string     `json:"applicant" gorm:"size:100"`
	CreatedAt   time.Time  `json:"created_at"`
}

func (FinanceInvoice) TableName() string {
	return "finance_invoices"
}

type AdvanceApplication struct {
	ID         int       `json:"id" gorm:"primaryKey;autoIncrement"`
	OrderID    *int      `json:"order_id"`
	Amount     float64   `json:"amount" gorm:"type:decimal(15,2);default:0"`
	Currency   string    `json:"currency" gorm:"size:10;default:CNY"`
	Reason     string    `json:"reason" gorm:"type:text"`
	RiskLevel  string    `json:"risk_level" gorm:"size:20;default:medium"`
	Status     string    `json:"status" gorm:"size:20;default:pending"`
	Applicant  string    `json:"applicant" gorm:"size:100"`
	Approver   string    `json:"approver" gorm:"size:100"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (AdvanceApplication) TableName() string {
	return "advance_applications"
}

type AdvanceLedger struct {
	ID             int        `json:"id" gorm:"primaryKey;autoIncrement"`
	ApplicationID  *int       `json:"application_id"`
	Amount         float64    `json:"amount" gorm:"type:decimal(15,2);default:0"`
	RepaidAmount   float64    `json:"repaid_amount" gorm:"type:decimal(15,2);default:0"`
	Interest       float64    `json:"interest" gorm:"type:decimal(10,2);default:0"`
	Status         string     `json:"status" gorm:"size:20;default:active"`
	DueDate        *time.Time `json:"due_date"`
	CreatedAt      time.Time  `json:"created_at"`
}

func (AdvanceLedger) TableName() string {
	return "advance_ledger"
}

type Settlement struct {
	ID             int        `json:"id" gorm:"primaryKey;autoIncrement"`
	OrderID        *int       `json:"order_id"`
	Type           string     `json:"type" gorm:"size:50"`
	Amount         float64    `json:"amount" gorm:"type:decimal(15,2);default:0"`
	Currency       string     `json:"currency" gorm:"size:10;default:CNY"`
	Status         string     `json:"status" gorm:"size:20;default:pending"`
	Applicant      string     `json:"applicant" gorm:"size:100"`
	SettlementDate *time.Time `json:"settlement_date"`
	CreatedAt      time.Time  `json:"created_at"`
}

func (Settlement) TableName() string {
	return "settlements"
}

type SettlementRecord struct {
	ID           int        `json:"id" gorm:"primaryKey;autoIncrement"`
	SettlementID *int       `json:"settlement_id"`
	Amount       float64    `json:"amount" gorm:"type:decimal(15,2);default:0"`
	Method       string     `json:"method" gorm:"size:50"`
	Date         *time.Time `json:"date"`
	Status       string     `json:"status" gorm:"size:20;default:pending"`
	CreatedAt    time.Time  `json:"created_at"`
}

func (SettlementRecord) TableName() string {
	return "settlement_records"
}

type TaxRefundDeclaration struct {
	ID           int       `json:"id" gorm:"primaryKey;autoIncrement"`
	OrderID      *int      `json:"order_id"`
	DeclarationNo string  `json:"declaration_no" gorm:"size:100"`
	Amount       float64   `json:"amount" gorm:"type:decimal(15,2);default:0"`
	Status       string    `json:"status" gorm:"size:20;default:ready_to_apply"`
	TaxSubjectID *int      `json:"tax_subject_id"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (TaxRefundDeclaration) TableName() string {
	return "tax_refund_declarations"
}

type TaxRefundSubject struct {
	ID                int       `json:"id" gorm:"primaryKey;autoIncrement"`
	Name              string    `json:"name" gorm:"size:200;not null"`
	TaxID             string    `json:"tax_id" gorm:"size:50"`
	QualificationType string    `json:"qualification_type" gorm:"size:100"`
	BankInfo          string    `json:"bank_info" gorm:"type:json"`
	Status            string    `json:"status" gorm:"size:20;default:active"`
	CreatedAt         time.Time `json:"created_at"`
}

func (TaxRefundSubject) TableName() string {
	return "tax_refund_subjects"
}
