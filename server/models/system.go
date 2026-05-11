package models

import "time"

type SystemLog struct {
	ID        int       `json:"id" gorm:"primaryKey;autoIncrement"`
	UserID    *int      `json:"user_id"`
	Action    string    `json:"action" gorm:"size:100"`
	Module    string    `json:"module" gorm:"size:50"`
	Detail    string    `json:"detail" gorm:"type:text"`
	IP        string    `json:"ip" gorm:"size:50"`
	CreatedAt time.Time `json:"created_at"`
}

func (SystemLog) TableName() string {
	return "system_logs"
}

type Dictionary struct {
	ID     int    `json:"id" gorm:"primaryKey;autoIncrement"`
	Type   string `json:"type" gorm:"size:50;not null"`
	Code   string `json:"code" gorm:"size:50;not null"`
	Label  string `json:"label" gorm:"size:200"`
	Value  string `json:"value" gorm:"size:200"`
	Sort   int    `json:"sort" gorm:"default:0"`
	Status string `json:"status" gorm:"size:20;default:enabled"`
}

func (Dictionary) TableName() string {
	return "dictionaries"
}

type Document struct {
	ID         int       `json:"id" gorm:"primaryKey;autoIncrement"`
	Name       string    `json:"name" gorm:"size:200;not null"`
	Type       string    `json:"type" gorm:"size:50"`
	Category   string    `json:"category" gorm:"size:50"`
	FilePath   string    `json:"file_path" gorm:"size:500"`
	FileSize   int64     `json:"file_size" gorm:"default:0"`
	UploadUser string    `json:"upload_user" gorm:"size:100"`
	Status     string    `json:"status" gorm:"size:20;default:active"`
	CreatedAt  time.Time `json:"created_at"`
}

func (Document) TableName() string {
	return "documents"
}

type Parameter struct {
	ID          int    `json:"id" gorm:"primaryKey;autoIncrement"`
	Key         string `json:"key" gorm:"unique;size:100;not null"`
	Value       string `json:"value" gorm:"type:text"`
	Description string `json:"description" gorm:"type:text"`
	Module      string `json:"module" gorm:"size:50"`
}

func (Parameter) TableName() string {
	return "parameters"
}

type Template struct {
	ID        int       `json:"id" gorm:"primaryKey;autoIncrement"`
	Name      string    `json:"name" gorm:"size:200;not null"`
	Type      string    `json:"type" gorm:"size:50"`
	Content   string    `json:"content" gorm:"type:json"`
	Status    string    `json:"status" gorm:"size:20;default:active"`
	CreatedAt time.Time `json:"created_at"`
}

func (Template) TableName() string {
	return "templates"
}

type Approval struct {
	ID          int       `json:"id" gorm:"primaryKey;autoIncrement"`
	Type        string    `json:"type" gorm:"size:50"`
	RefID       *int      `json:"ref_id"`
	Applicant   string    `json:"applicant" gorm:"size:100"`
	CurrentStep int       `json:"current_step" gorm:"default:1"`
	Steps       string    `json:"steps" gorm:"type:json"`
	Status      string    `json:"status" gorm:"size:20;default:pending"`
	Result      string    `json:"result" gorm:"type:text"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (Approval) TableName() string {
	return "approvals"
}

type CreditRecord struct {
	ID          int       `json:"id" gorm:"primaryKey;autoIncrement"`
	CustomerID  *int      `json:"customer_id"`
	Type        string    `json:"type" gorm:"size:50"`
	Amount      float64   `json:"amount" gorm:"type:decimal(15,2);default:0"`
	OverdueDays int       `json:"overdue_days" gorm:"default:0"`
	Status      string    `json:"status" gorm:"size:20;default:normal"`
	CreatedAt   time.Time `json:"created_at"`
}

func (CreditRecord) TableName() string {
	return "credit_records"
}

type Evaluation struct {
	ID           int       `json:"id" gorm:"primaryKey;autoIncrement"`
	PartnerID    *int      `json:"partner_id"`
	PartnerType  string    `json:"partner_type" gorm:"size:50"`
	OrderID      *int      `json:"order_id"`
	Dimensions   string    `json:"dimensions" gorm:"type:json"`
	OverallScore float64   `json:"overall_score" gorm:"type:decimal(3,1);default:0"`
	Evaluator    string    `json:"evaluator" gorm:"size:100"`
	Remark       string    `json:"remark" gorm:"type:text"`
	CreatedAt    time.Time `json:"created_at"`
}

func (Evaluation) TableName() string {
	return "evaluations"
}

type Followup struct {
	ID         int        `json:"id" gorm:"primaryKey;autoIncrement"`
	CustomerID *int       `json:"customer_id"`
	Type       string     `json:"type" gorm:"size:50"`
	Content    string     `json:"content" gorm:"type:text"`
	NextDate   *time.Time `json:"next_date"`
	Operator   string     `json:"operator" gorm:"size:100"`
	Status     string     `json:"status" gorm:"size:20;default:pending"`
	CreatedAt  time.Time  `json:"created_at"`
}

func (Followup) TableName() string {
	return "followups"
}
