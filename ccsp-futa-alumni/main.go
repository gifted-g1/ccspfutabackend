package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"

	"ccsp-futa-alumni/db"
	"ccsp-futa-alumni/routes"
	"ccsp-futa-alumni/handlers"
)

func main() {
	// Init DB (MySQL)
	if err := db.Init(); err != nil {
		log.Fatalf("failed to init db: %v", err)
	}

	// create default admin user if not exists
	if err := db.CreateDefaultUser(); err != nil {
		log.Fatalf("failed to create default user: %v", err)
	}

	r := gin.Default()

	// health
	r.GET("/", func(c *gin.Context) { c.String(200, "CCSP Alumni Backend") })

	// public
	r.POST("/register", handlers.RegisterHandler)
	r.POST("/login", handlers.LoginHandler)
	r.POST("/logout", handlers.LogoutHandler)

	// protected routes group
	api := r.Group("/api/v1")
	routes.RegisterProtected(api)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("listening on :%s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
