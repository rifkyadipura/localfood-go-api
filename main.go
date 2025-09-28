// LOKASI: main.go
package main

import (
	"localfood-go-api/controllers"
	"localfood-go-api/database"
	"localfood-go-api/middlewares"

	"github.com/gin-contrib/cors"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func init() {
	godotenv.Load()
	database.ConnectDatabase()
}

func main() {
	r := gin.Default()

	// --- KONFIGURASI CORS ---
	// Izinkan request dari asal frontend React Anda (Vite biasanya berjalan di port 5173)
	config := cors.DefaultConfig()
	config.AllowOrigins = []string{"http://localhost:5173"} // <-- URL frontend Anda
	config.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	config.AllowHeaders = []string{"Origin", "Content-Type", "Authorization"}
	r.Use(cors.New(config)) // <-- Terapkan sebagai middleware global

	// --- RUTE PUBLIK ---
	public := r.Group("/api")
	{
		public.POST("/register", controllers.Register)
		public.POST("/login", controllers.Login)
	}

	// --- RUTE YANG PERLU LOGIN ---
	protected := r.Group("/api")
	protected.Use(middlewares.RequireAuth) // Semua rute di grup ini wajib pakai token
	{
		// Rute untuk user
		protected.GET("/user", controllers.GetCurrentUser)

		// Rute untuk menu yang bisa diakses SEMUA user yang login
		protected.GET("/menus", controllers.GetAllMenus)
		protected.GET("/menus/:id", controllers.GetMenuByID)

		// Grup Rute yang HANYA BISA DIAKSES ADMIN
		// Middleware RequireAdmin dijalankan setelah RequireAuth
		admin := protected.Group("/admin")
		admin.Use(middlewares.RequireAdmin)
		{
			admin.POST("/menus", controllers.CreateMenu)
			admin.PUT("/menus/:id", controllers.UpdateMenu)
			admin.DELETE("/menus/:id", controllers.DeleteMenu)
		}
	}

	r.Run()
}
