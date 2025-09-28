// LOKASI: controllers/menu_controller.go
package controllers

import (
	"localfood-go-api/database"
	"localfood-go-api/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

// GetAllMenus menangani request GET /api/menus
func GetAllMenus(c *gin.Context) {
	var menus []models.Menu
	database.DB.Find(&menus)
	c.JSON(http.StatusOK, menus)
}

// GetMenuByID menangani request GET /api/menus/:id
func GetMenuByID(c *gin.Context) {
	var menu models.Menu
	if err := database.DB.First(&menu, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "menu tidak ditemukan"})
		return
	}
	c.JSON(http.StatusOK, menu)
}

// CreateMenu menangani request POST /api/admin/menus
func CreateMenu(c *gin.Context) {
	var body struct {
		Name        string  `json:"name" binding:"required"`
		Description string  `json:"description"`
		Price       float64 `json:"price" binding:"required,gt=0"`
	}

	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "input tidak valid, pastikan nama dan harga diisi"})
		return
	}

	menu := models.Menu{Name: body.Name, Description: body.Description, Price: body.Price}
	result := database.DB.Create(&menu)

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal membuat menu"})
		return
	}
	c.JSON(http.StatusCreated, menu)
}

// UpdateMenu menangani request PUT /api/admin/menus/:id
func UpdateMenu(c *gin.Context) {
	var menu models.Menu
	if err := database.DB.First(&menu, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "menu tidak ditemukan"})
		return
	}

	var body struct {
		Name        string  `json:"name" binding:"required"`
		Description string  `json:"description"`
		Price       float64 `json:"price" binding:"required,gt=0"`
	}

	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "input tidak valid"})
		return
	}

	database.DB.Model(&menu).Updates(models.Menu{Name: body.Name, Description: body.Description, Price: body.Price})
	c.JSON(http.StatusOK, menu)
}

// DeleteMenu menangani request DELETE /api/admin/menus/:id
func DeleteMenu(c *gin.Context) {
	var menu models.Menu
	if err := database.DB.First(&menu, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "menu tidak ditemukan"})
		return
	}
	database.DB.Delete(&menu)
	c.JSON(http.StatusOK, gin.H{"message": "menu berhasil dihapus"})
}
