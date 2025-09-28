// LOKASI: middlewares/auth_middleware.go
package middlewares

import (
	"fmt"
	"localfood-go-api/database"
	"localfood-go-api/models"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func RequireAuth(c *gin.Context) {
	// 1. Ambil header "Authorization" dari request
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "authorization header dibutuhkan"})
		return
	}

	// 2. Pisahkan "Bearer " dari token-nya
	tokenString := strings.TrimPrefix(authHeader, "Bearer ")
	if tokenString == authHeader { // Cek jika prefix "Bearer " tidak ada
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "format token harus 'Bearer [token]'"})
		return
	}

	// 3. Parse dan validasi token JWT
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		// Pastikan metode signing token adalah HMAC (sesuai yang kita gunakan saat membuat token)
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		// Kembalikan secret key untuk proses verifikasi
		return []byte(os.Getenv("JWT_SECRET")), nil
	})

	if err != nil {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "token tidak valid atau formatnya salah"})
		return
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		// 4. Cek apakah token sudah kadaluarsa
		if float64(time.Now().Unix()) > claims["exp"].(float64) {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "token sudah kadaluarsa"})
			return
		}

		// 5. Cari user di database berdasarkan ID dari token (claim "sub")
		var user models.User
		database.DB.First(&user, claims["sub"])

		// Pastikan user tersebut masih ada di database
		if user.ID == 0 {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "user pemilik token tidak ditemukan"})
			return
		}

		// 6. Jika semua valid, lampirkan data user ke context request
		c.Set("user", user)

		// Lanjutkan ke handler/controller berikutnya
		c.Next()
	} else {
		// Jika token tidak valid karena alasan lain (misalnya, signature salah)
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "token tidak valid"})
	}
}
