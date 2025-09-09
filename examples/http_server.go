package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	"github.com/luna4dev/airlock-client/middleware"
)

func httpServer() {
	// Set environment variables
	os.Setenv("JWT_SECRET", "jumping-jackis-17-years-o!d")
	os.Setenv("JWT_ISSUER", "airlock-dev")

	// Create HTTP server with middleware
	mux := http.NewServeMux()

	// Protected route that uses context
	protectedHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Step 5: Extract user from context that middleware put there
		user, exists := middleware.GetUserFromContext(r.Context())
		if !exists {
			// This shouldn't happen if middleware is working correctly
			http.Error(w, "No user in context", http.StatusInternalServerError)
			return
		}

		// Use the user data from context
		response := map[string]interface{}{
			"message":    "Hello from protected endpoint!",
			"user_id":    user.UserID,
			"issuer":     user.Issuer,
			"subject":    user.Subject,
			"expires_at": user.ExpiresAt.Time.Format("2006-01-02 15:04:05"),
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	})

	// Apply middleware to protected route
	mux.Handle("/protected", middleware.AuthMiddleware(protectedHandler))

	// Public route (no middleware)
	mux.HandleFunc("/public", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"message": "This is a public endpoint",
		})
	})

	fmt.Println("Server starting on :8080")
	fmt.Println("Try:")
	fmt.Println("  curl http://localhost:8080/public")
	fmt.Println("  curl -H 'Authorization: Bearer <your-jwt>' http://localhost:8080/protected")

	http.ListenAndServe(":8080", mux)
}
