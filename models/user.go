// LOKASI: models/user.go
package models

import "gorm.io/gorm"

type User struct {
	gorm.Model
	Name     string `gorm:"size:255;not null" json:"name"`
	Email    string `gorm:"size:255;not null;unique" json:"email"`
	Password string `gorm:"size:255;not null" json:"-"` // Tanda - agar tidak ditampilkan di JSON
	Role     string `gorm:"size:50;not null;default:'pelanggan'" json:"role"`
}
