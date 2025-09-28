// LOKASI: middlewares/admin_middleware.go
package middlewares

import (
	"localfood-go-api/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

// RequireAdmin adalah middleware untuk memeriksa apakah user memiliki peran 'admin'
// Middleware ini HARUS dijalankan SETELAH middleware RequireAuth
func RequireAdmin(c *gin.Context) {
	// Ambil data user yang sudah dilampirkan oleh middleware RequireAuth
	userInterface, exists := c.Get("user")
	if !exists {
		// Ini seharusnya tidak terjadi jika RequireAuth dijalankan lebih dulu
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "user tidak ditemukan di context"})
		return
	}

	// Konversi interface ke struct User
	user := userInterface.(models.User)

	// Cek peran user
	if user.Role != "admin" {
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "akses ditolak: rute ini hanya untuk admin"})
		return
	}

	// Jika user adalah admin, lanjutkan ke handler berikutnya
	c.Next()
}
