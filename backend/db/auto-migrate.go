package db

import (
	"github.com/addcx1developer/ticket-booking-go-react/models"
	"gorm.io/gorm"
)

func DBMigrator(db *gorm.DB) error {
	return db.AutoMigrate(&models.Event{})
}
