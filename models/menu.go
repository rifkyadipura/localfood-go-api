// LOKASI: models/menu.go
package models

import "gorm.io/gorm"

type Menu struct {
	gorm.Model
	Name        string  `gorm:"size:255;not null" json:"name"`
	Description string  `gorm:"type:text" json:"description"`
	Price       float64 `gorm:"not null" json:"price"`
}
