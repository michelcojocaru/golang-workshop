package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
)

// ============================================
// DATA MODELS
// ============================================

// InterestPolicy represents an interest rate policy for savings accounts
type InterestPolicy struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Rate        float64 `json:"rate"`        // annual rate as percentage (e.g., 2.5 = 2.5%)
	MinBalance  float64 `json:"min_balance"` // minimum balance required to earn interest
	Description string  `json:"description"`
	IsActive    bool    `json:"is_active"`
}

// InterestCalculationRequest represents a request to calculate interest
type InterestCalculationRequest struct {
	AccountID string  `json:"account_id"`
	Balance   float64 `json:"balance"`
	PolicyID  string  `json:"policy_id"`
	Days      int     `json:"days"`
}

// InterestCalculationResponse represents the result of an interest calculation
type InterestCalculationResponse struct {
	AccountID      string  `json:"account_id"`
	Principal      float64 `json:"principal"`
	InterestAmount float64 `json:"interest_amount"`
	NewBalance     float64 `json:"new_balance"`
	PolicyApplied  string  `json:"policy_applied"`
	AnnualRate     float64 `json:"annual_rate"`
}

// ============================================
// IN-MEMORY DATABASE
// ============================================

// policies stores all interest policies (key = policy ID)
var policies = map[string]InterestPolicy{
	"policy-001": {
		ID:          "policy-001",
		Name:        "Standard Savings",
		Rate:        1.5,
		MinBalance:  100.0,
		Description: "Basic savings account interest rate",
		IsActive:    true,
	},
	"policy-002": {
		ID:          "policy-002",
		Name:        "Premium Savings",
		Rate:        2.5,
		MinBalance:  1000.0,
		Description: "Higher rate for premium accounts",
		IsActive:    true,
	},
	"policy-003": {
		ID:          "policy-003",
		Name:        "Youth Savings",
		Rate:        3.0,
		MinBalance:  0.0,
		Description: "Special rate for customers under 25",
		IsActive:    true,
	},
}

// ============================================
// HELPER FUNCTIONS
// ============================================

// sendJSON sends a JSON response with the given status code
func sendJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// sendError sends an error response with the given status code and message
func sendError(w http.ResponseWriter, status int, message string) {
	sendJSON(w, status, map[string]string{"error": message})
}

// getIDFromPath extracts the ID from URL path (e.g., "/api/v1/policies/policy-001" -> "policy-001")
func getIDFromPath(path string, prefix string) string {
	return strings.TrimPrefix(path, prefix)
}

// ============================================
// HTTP HANDLERS
// ============================================

// handleHealth checks if the server is running
func handleHealth(w http.ResponseWriter, r *http.Request) {
	sendJSON(w, http.StatusOK, map[string]string{
		"status":  "healthy",
		"service": "interest-service",
	})
}

// handlePolicies handles GET (list all) and POST (create) for /api/v1/policies
func handlePolicies(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case "GET":
		// Return all policies as a list
		allPolicies := make([]InterestPolicy, 0)
		for _, p := range policies {
			allPolicies = append(allPolicies, p)
		}
		sendJSON(w, http.StatusOK, allPolicies)

	case "POST":
		// Create a new policy
		var newPolicy InterestPolicy
		err := json.NewDecoder(r.Body).Decode(&newPolicy)
		if err != nil {
			sendError(w, http.StatusBadRequest, "Invalid JSON: "+err.Error())
			return
		}

		// Validate required fields
		if newPolicy.ID == "" || newPolicy.Name == "" {
			sendError(w, http.StatusBadRequest, "ID and Name are required")
			return
		}

		// Check if policy already exists
		if _, exists := policies[newPolicy.ID]; exists {
			sendError(w, http.StatusConflict, "Policy already exists")
			return
		}

		// Save the new policy
		policies[newPolicy.ID] = newPolicy
		sendJSON(w, http.StatusCreated, newPolicy)

	default:
		sendError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

// handlePolicyByID handles GET, PUT, DELETE for /api/v1/policies/{id}
func handlePolicyByID(w http.ResponseWriter, r *http.Request) {
	// Extract the policy ID from the URL path
	id := getIDFromPath(r.URL.Path, "/api/v1/policies/")

	if id == "" {
		sendError(w, http.StatusBadRequest, "Policy ID is required")
		return
	}

	switch r.Method {
	case "GET":
		// Return a single policy by ID
		policy, exists := policies[id]
		if !exists {
			sendError(w, http.StatusNotFound, "Policy not found")
			return
		}
		sendJSON(w, http.StatusOK, policy)

	case "PUT":
		// Update an existing policy
		if _, exists := policies[id]; !exists {
			sendError(w, http.StatusNotFound, "Policy not found")
			return
		}

		var updatedPolicy InterestPolicy
		err := json.NewDecoder(r.Body).Decode(&updatedPolicy)
		if err != nil {
			sendError(w, http.StatusBadRequest, "Invalid JSON: "+err.Error())
			return
		}

		// Keep the ID from the URL
		updatedPolicy.ID = id
		policies[id] = updatedPolicy
		sendJSON(w, http.StatusOK, updatedPolicy)

	case "DELETE":
		// Delete a policy
		if _, exists := policies[id]; !exists {
			sendError(w, http.StatusNotFound, "Policy not found")
			return
		}

		delete(policies, id)
		w.WriteHeader(http.StatusNoContent) // 204 - success with no content

	default:
		sendError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

// handleCalculate calculates interest for a given account and policy
func handleCalculate(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		sendError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var req InterestCalculationRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		sendError(w, http.StatusBadRequest, "Invalid JSON: "+err.Error())
		return
	}

	// Find the policy
	policy, exists := policies[req.PolicyID]
	if !exists {
		sendError(w, http.StatusNotFound, "Policy not found")
		return
	}

	// Check minimum balance requirement
	if req.Balance < policy.MinBalance {
		sendError(w, http.StatusBadRequest, "Balance below minimum requirement")
		return
	}

	// Calculate interest using formula: Principal * (Rate/100) * (Days/365)
	annualRate := policy.Rate / 100.0
	dailyRate := annualRate / 365.0
	interestAmount := req.Balance * dailyRate * float64(req.Days)

	response := InterestCalculationResponse{
		AccountID:      req.AccountID,
		Principal:      req.Balance,
		InterestAmount: interestAmount,
		NewBalance:     req.Balance + interestAmount,
		PolicyApplied:  policy.Name,
		AnnualRate:     policy.Rate,
	}

	sendJSON(w, http.StatusOK, response)
}

// ============================================
// MAIN - Entry point
// ============================================

func main() {
	// Register routes
	http.HandleFunc("/health", handleHealth)
	http.HandleFunc("/api/v1/policies", handlePolicies)
	http.HandleFunc("/api/v1/policies/", handlePolicyByID)
	http.HandleFunc("/api/v1/calculate", handleCalculate)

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
