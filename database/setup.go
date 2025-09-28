// LOKASI: database/setup.go
package database

import (
	"fmt"
	"localfood-go-api/models" // pastikan nama modul sesuai
	"os"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDatabase() {
	// ... (kode koneksi yang sudah ada) ...
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_NAME"),
	)
	database, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("gagal terhubung ke database!")
	}

	// Tambahkan &models.Menu{} di sini
	err = database.AutoMigrate(&models.User{}, &models.Menu{})
	if err != nil {
		panic("gagal melakukan migrasi database!")
	}

	DB = database
}
