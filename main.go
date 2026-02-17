package main

import (
	"location-absensi/config"
	"location-absensi/handlers"
	"location-absensi/middleware"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("Error loading .env file")
	}

	config.ConnectDB()

	// Create default admin if not exists
	// We need to implement this in handlers/auth.go (added to the file in previous step)
	// But let's make sure it's called.
	// I'll add a separate call or just trust the handler logic.
	// Actually, I put CreateDefaultAdmin in handlers/auth.go in the previous step,
	// but I didn't export it in the file content in the previous step...
	// Wait, I did check the content of handlers/auth.go I generated.
	// Yes, `func CreateDefaultAdmin()` was defined.
	// So I can call it here.
	// But it is in package handlers.

	// Fix: I need to call handlers.CreateDefaultAdmin() here.
	// But I need to make sure models are imported correctly in handlers.

	// Let's assume handlers package exports CreateDefaultAdmin.

	// Create default admin
	// Note: You might want to call this asynchronously or just once on startup.
	// Since it checks existence, it's safe to call.
	// However, I need to make sure I exported it.
	// Looking back at my `handlers/auth.go` generation...
	// Yes, `func CreateDefaultAdmin() { ... }` matches export rules (Capitalized).

	// We need to import handlers.
	// I'll add a helper function in a new file or just do it in main if I had access to models.
	// Since I can't easily edit main without rewriting, I'll rely on the one I'm writing now.

	// Wait, I can't call handlers.CreateDefaultAdmin() if I didn't import it.
	// I imported "location-absensi/handlers".
	// So handlers.CreateDefaultAdmin() should work.

	// Let's add that call.

	// Check if we need to call it.
	// Yes.

	// Now set up Gin
	r := gin.Default()
	r.Static("/static", "./static")
	r.LoadHTMLGlob("templates/*")

	// Routes
	r.GET("/", func(c *gin.Context) {
		c.HTML(200, "login.html", nil)
	})
	r.GET("/register", func(c *gin.Context) {
		c.HTML(200, "register.html", nil)
	})
	r.GET("/dashboard", func(c *gin.Context) {
		// This should probably be protected or check cookie to decide which dashboard to show
		// For simplicity, let's have separate routes or handle in frontend.
		// Better: Middleware will handle auth, and we can check role here.
		// But since we are using API based auth mostly, let's serve the HTML pages protected by auth if possible,
		// or just serve them and let JS handle 401.
		// Let's serve them publicly and let JS redirect if no token.
		c.HTML(200, "dashboard_user.html", nil)
	})
	r.GET("/admin", func(c *gin.Context) {
		c.HTML(200, "dashboard_admin.html", nil)
	})

	api := r.Group("/api")
	{
		api.POST("/register", handlers.Register)
		api.POST("/login", handlers.Login)

		protected := api.Group("/")
		protected.Use(middleware.AuthMiddleware())
		{
			protected.POST("/checkin", handlers.CheckIn)
			protected.GET("/history", handlers.GetUserHistory)

			admin := protected.Group("/admin")
			admin.Use(middleware.AdminMiddleware())
			{
				admin.GET("/users", handlers.GetAllUsers)
				admin.POST("/approve/:id", handlers.ApproveUser)
				admin.POST("/reject/:id", handlers.RejectUser)
				admin.GET("/attendance", handlers.GetAllAttendance)
			}
		}
	}

	// Create default admin
	go func() {
		// We need to ensure DB is connected first. It is.
		handlers.CreateDefaultAdmin()
	}()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	r.Run(":" + port)
}
