package domain

import "time"

// FailedDelivery records an email that could not be delivered.
type FailedDelivery struct {
	ID        int       `gorm:"primaryKey" json:"id"`
	ContactID int       `gorm:"index" json:"contact_id"`
	Contact   Contact   `gorm:"foreignKey:ContactID" json:"contact,omitempty"`
	ErrorMsg  string    `json:"error_msg"`
	CreatedAt time.Time `json:"created_at"`
}
