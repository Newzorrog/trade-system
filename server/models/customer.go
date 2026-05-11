package models

import "time"

type Customer struct {
	ID            int       `json:"id" gorm:"primaryKey;autoIncrement"`
	Code          string    `json:"code" gorm:"unique;size:50;not null"`
	Name          string    `json:"name" gorm:"size:200;not null"`
	Type          string    `json:"type" gorm:"size:20;default:domestic"`
	Country       string    `json:"country" gorm:"size:100"`
	Address       string    `json:"address" gorm:"type:text"`
	LegalRep      string    `json:"legal_rep" gorm:"size:100"`
	Contacts      string    `json:"contacts" gorm:"type:json"`
	CreditRating  string    `json:"credit_rating" gorm:"size:20"`
	PaymentTerms  string    `json:"payment_terms" gorm:"size:100"`
	Currency      string    `json:"currency" gorm:"size:10;default:CNY"`
	OverdueCount  int       `json:"overdue_count" gorm:"default:0"`
	Status        string    `json:"status" gorm:"size:20;default:active"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
	// Virtual fields for frontend compatibility (not stored in DB)
	CreditLevel   string    `json:"credit_level" gorm:"-"`
	ContactPerson string    `json:"contact_person" gorm:"-"`
	ContactPhone  string    `json:"contact_phone" gorm:"-"`
	Email         string    `json:"email" gorm:"-"`
	Remark        string    `json:"remark" gorm:"-"`
}

func (Customer) TableName() string {
	return "customers"
}

type Supplier struct {
	ID            int       `json:"id" gorm:"primaryKey;autoIncrement"`
	Code          string    `json:"code" gorm:"unique;size:50;not null"`
	Name          string    `json:"name" gorm:"size:200;not null"`
	Type          string    `json:"type" gorm:"size:50"`
	ContactPerson string    `json:"contact_person" gorm:"size:100"`
	Phone         string    `json:"contact_phone" gorm:"column:phone;size:20"`
	Email         string    `json:"email" gorm:"size:100"`
	Address       string    `json:"address" gorm:"type:text"`
	BankInfo      string    `json:"bank_info" gorm:"type:json"`
	Status        string    `json:"status" gorm:"size:20;default:active"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
	Remark        string    `json:"remark" gorm:"-"`
}

func (Supplier) TableName() string {
	return "suppliers"
}

type Factory struct {
	ID                int       `json:"id" gorm:"primaryKey;autoIncrement"`
	Code              string    `json:"code" gorm:"unique;size:50;not null"`
	Name              string    `json:"name" gorm:"size:200;not null"`
	ContactPerson     string    `json:"contact_person" gorm:"size:100"`
	Phone             string    `json:"contact_phone" gorm:"column:phone;size:20"`
	Email             string    `json:"email" gorm:"size:100"`
	Address           string    `json:"address" gorm:"type:text"`
	QualificationType string    `json:"qualification_type" gorm:"size:100"`
	ProductionCapacity string   `json:"production_capacity" gorm:"size:200"`
	Status            string    `json:"status" gorm:"size:20;default:active"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
	Remark            string    `json:"remark" gorm:"-"`
}

func (Factory) TableName() string {
	return "factories"
}

type Agency struct {
	ID            int       `json:"id" gorm:"primaryKey;autoIncrement"`
	Code          string    `json:"code" gorm:"unique;size:50;not null"`
	Name          string    `json:"name" gorm:"size:200;not null"`
	Type          string    `json:"type" gorm:"size:20;default:agency"`
	ContactPerson string    `json:"contact_person" gorm:"size:100"`
	Phone         string    `json:"contact_phone" gorm:"column:phone;size:20"`
	Email         string    `json:"email" gorm:"size:100"`
	Address       string    `json:"address" gorm:"type:text"`
	Qualification string    `json:"qualification" gorm:"type:json"`
	FeeItems      string    `json:"fee_items" gorm:"type:json"`
	Status        string    `json:"status" gorm:"size:20;default:active"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
	Remark        string    `json:"remark" gorm:"-"`
}

func (Agency) TableName() string {
	return "agencies"
}

type OverseasCustomer struct {
	ID           int       `json:"id" gorm:"primaryKey;autoIncrement"`
	Code         string    `json:"code" gorm:"unique;size:50;not null"`
	Name         string    `json:"name" gorm:"size:200;not null"`
	Country      string    `json:"country" gorm:"size:100"`
	Address      string    `json:"address" gorm:"type:text"`
	Contacts     string    `json:"contacts" gorm:"type:json"`
	CreditRating string    `json:"credit_rating" gorm:"size:20"`
	Currency     string    `json:"currency" gorm:"size:10;default:USD"`
	PaymentTerms string    `json:"payment_terms" gorm:"size:100"`
	Status       string    `json:"status" gorm:"size:20;default:active"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	// Virtual fields for frontend compatibility
	CreditLevel   string `json:"credit_level" gorm:"-"`
	ContactPerson string `json:"contact_person" gorm:"-"`
	ContactPhone  string `json:"contact_phone" gorm:"-"`
	Email         string `json:"email" gorm:"-"`
	EnglishName   string `json:"english_name" gorm:"-"`
	Region        string `json:"region" gorm:"-"`
	Remark        string `json:"remark" gorm:"-"`
}

func (OverseasCustomer) TableName() string {
	return "overseas_customers"
}

type Product struct {
	ID            int       `json:"id" gorm:"primaryKey;autoIncrement"`
	Code          string    `json:"code" gorm:"unique;size:50;not null"`
	Name          string    `json:"name" gorm:"size:200;not null"`
	Model         string    `json:"model" gorm:"size:200"`
	HSCode        string    `json:"hs_code" gorm:"size:20"`
	Unit          string    `json:"unit" gorm:"size:20"`
	Category      string    `json:"category" gorm:"size:100"`
	Specification string    `json:"specification" gorm:"type:json"`
	Status        string    `json:"status" gorm:"size:20;default:active"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
	Remark        string    `json:"remark" gorm:"-"`
}

func (Product) TableName() string {
	return "products"
}

type MerchantManagement struct {
	ID            int       `json:"id" gorm:"primaryKey;autoIncrement"`
	Code          string    `json:"code" gorm:"unique;size:50;not null"`
	Name          string    `json:"name" gorm:"size:200;not null"`
	Type          string    `json:"type" gorm:"size:50"`
	ContactPerson string    `json:"contact_person" gorm:"size:100"`
	Phone         string    `json:"contact_phone" gorm:"column:phone;size:20"`
	Email         string    `json:"email" gorm:"size:100"`
	Address       string    `json:"address" gorm:"type:text"`
	Status        string    `json:"status" gorm:"size:20;default:active"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
	Remark        string    `json:"remark" gorm:"-"`
}

func (MerchantManagement) TableName() string {
	return "merchant_management"
}
