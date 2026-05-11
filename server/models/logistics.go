package models

import "time"

type LogisticsEntrustment struct {
	ID            int       `json:"id" gorm:"primaryKey;autoIncrement"`
	OrderID       *int      `json:"order_id"`
	ForwarderID   *int      `json:"forwarder_id"`
	ShipmentType  string    `json:"shipment_type" gorm:"size:50"`
	Origin        string    `json:"origin" gorm:"size:200"`
	Destination   string    `json:"destination" gorm:"size:200"`
	Containers    string    `json:"containers" gorm:"type:json"`
	Status        string    `json:"status" gorm:"size:20;default:draft"`
	CreatedAt     time.Time `json:"created_at"`
}

func (LogisticsEntrustment) TableName() string {
	return "logistics_entrustments"
}

type LogisticsBooking struct {
	ID             int        `json:"id" gorm:"primaryKey;autoIncrement"`
	EntrustmentID  *int       `json:"entrustment_id"`
	BookingNo      string     `json:"booking_no" gorm:"size:100"`
	Vessel         string     `json:"vessel" gorm:"size:100"`
	Voyage         string     `json:"voyage" gorm:"size:50"`
	ETD            *time.Time `json:"etd"`
	ETA            *time.Time `json:"eta"`
	Status         string     `json:"status" gorm:"size:20;default:booking"`
	CreatedAt      time.Time  `json:"created_at"`
}

func (LogisticsBooking) TableName() string {
	return "logistics_bookings"
}

type PackingList struct {
	ID          int       `json:"id" gorm:"primaryKey;autoIncrement"`
	OrderID     *int      `json:"order_id"`
	ContainerNo string    `json:"container_no" gorm:"size:50"`
	SealNo      string    `json:"seal_no" gorm:"size:50"`
	Goods       string    `json:"goods" gorm:"type:json"`
	GrossWeight float64   `json:"gross_weight" gorm:"type:decimal(10,2);default:0"`
	NetWeight   float64   `json:"net_weight" gorm:"type:decimal(10,2);default:0"`
	Volume      float64   `json:"volume" gorm:"type:decimal(10,2);default:0"`
	CreatedAt   time.Time `json:"created_at"`
}

func (PackingList) TableName() string {
	return "packing_lists"
}

type LogisticsTracking struct {
	ID         int        `json:"id" gorm:"primaryKey;autoIncrement"`
	ShipmentID *int       `json:"shipment_id"`
	Location   string     `json:"location" gorm:"size:200"`
	Status     string     `json:"status" gorm:"size:50"`
	Timestamp  *time.Time `json:"timestamp"`
	Remark     string     `json:"remark" gorm:"type:text"`
}

func (LogisticsTracking) TableName() string {
	return "logistics_tracking"
}

type CustomsEntrustment struct {
	ID              int       `json:"id" gorm:"primaryKey;autoIncrement"`
	OrderID         *int      `json:"order_id"`
	CustomsAgent    string    `json:"customs_agent" gorm:"size:200"`
	DeclarationType string    `json:"declaration_type" gorm:"size:50"`
	Port            string    `json:"port" gorm:"size:100"`
	Status          string    `json:"status" gorm:"size:20;default:draft"`
	CreatedAt       time.Time `json:"created_at"`
}

func (CustomsEntrustment) TableName() string {
	return "customs_entrustments"
}

type CustomsDeclaration struct {
	ID             int       `json:"id" gorm:"primaryKey;autoIncrement"`
	EntrustmentID  *int      `json:"entrustment_id"`
	DeclarationNo  string    `json:"declaration_no" gorm:"size:100"`
	Items          string    `json:"items" gorm:"type:json"`
	Status         string    `json:"status" gorm:"size:20;default:Draft"`
	CreatedAt      time.Time `json:"created_at"`
}

func (CustomsDeclaration) TableName() string {
	return "customs_declarations"
}
