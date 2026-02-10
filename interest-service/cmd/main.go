// Package main is the entry point for the Interest Service.
// It registers routes and starts the HTTP server.
package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/michelcojocaru/piggybank-interest-service/internal/interest"
)

func main() {
	// Register routes
	http.HandleFunc("/health", interest.HandleHealth)
	http.HandleFunc("/api/v1/policies", interest.HandlePolicies)
	http.HandleFunc("/api/v1/policies/", interest.HandlePolicyByID)
	http.HandleFunc("/api/v1/calculate", interest.HandleCalculate)

	// Print startup message
	fmt.Println("==============================================")
	fmt.Println("  The Piggy Bank - Interest Service")
	fmt.Println("==============================================")
	fmt.Println()
	fmt.Println("Server running on http://localhost:8080")
	fmt.Println()
	fmt.Println("Endpoints:")
	fmt.Println("  GET    /health              - Health check")
	fmt.Println("  GET    /api/v1/policies     - Get all policies")
	fmt.Println("  POST   /api/v1/policies     - Create policy")
	fmt.Println("  GET    /api/v1/policies/ID  - Get policy by ID")
	fmt.Println("  PUT    /api/v1/policies/ID  - Update policy")
	fmt.Println("  DELETE /api/v1/policies/ID  - Delete policy")
	fmt.Println("  POST   /api/v1/calculate    - Calculate interest")
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop")
	fmt.Println("==============================================")

	// Start the server on port 8080
	log.Fatal(http.ListenAndServe(":8080", nil))
}
