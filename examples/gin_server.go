package main

import (
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/luna4dev/airlock-client/middleware"
)

func ginServer() {
	// Set environment variables
	os.Setenv("JWT_SECRET", "jumping-jackis-17-years-o!d")
	os.Setenv("JWT_ISSUER", "airlock-dev")

	r := gin.Default()

	// Public route (no middleware)
	r.GET("/public", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "This is a public endpoint",
		})
	})

	// Protected group with middleware
	protected := r.Group("/")
	protected.Use(middleware.GinAuthMiddleware())
	{
		protected.GET("/protected", func(c *gin.Context) {
			// Step 5: Extract user from Gin context that middleware put there
			user, exists := middleware.GetUserFromGinContext(c)
			if !exists {
				// This shouldn't happen if middleware is working correctly
				c.JSON(http.StatusInternalServerError, gin.H{"error": "No user in context"})
				return
			}

			// Use the user data from context
			c.JSON(http.StatusOK, gin.H{
				"message":    "Hello from protected endpoint!",
				"user_id":    user.UserID,
				"issuer":     user.Issuer,
				"subject":    user.Subject,
				"expires_at": user.ExpiresAt.Time.Format("2006-01-02 15:04:05"),
			})
		})

		protected.GET("/profile", func(c *gin.Context) {
			// Another example: Simple user profile endpoint
			user, exists := middleware.GetUserFromGinContext(c)
			if !exists {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "No user in context"})
				return
			}

			c.JSON(http.StatusOK, gin.H{
				"user_id": user.UserID,
				"profile": "User profile data here...",
			})
		})
	}

	r.Run(":8080") // listen and serve on 0.0.0.0:8080
}
