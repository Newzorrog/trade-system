package models

import (
	"database/sql/driver"
	"encoding/json"
	"time"
)

// JSON type for GORM
type JSON json.RawMessage

func (j *JSON) Scan(value interface{}) error {
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}
	*j = JSON(bytes)
	return nil
}

func (j JSON) Value() (driver.Value, error) {
	if len(j) == 0 {
		return nil, nil
	}
	return []byte(j), nil
}

// Base model
type BaseModel struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

// Merchant
type Merchant struct {
	BaseModel
	Code          string `gorm:"uniqueIndex;size:50;not null" json:"code"`
	Name          string `gorm:"size:200;not null" json:"name"`
	Type          string `gorm:"size:50" json:"type"`
	ContactPerson string `gorm:"size:100" json:"contact_person"`
	Phone         string `gorm:"column:phone;size:20" json:"contact_phone"`
	Email         string `gorm:"size:100" json:"email"`
	Address       string `gorm:"type:text" json:"address"`
	Remark        string `gorm:"type:text" json:"remark"`
	Status        string `gorm:"size:20;default:active" json:"status"`
}

func (Merchant) TableName() string { return "merchants" }
