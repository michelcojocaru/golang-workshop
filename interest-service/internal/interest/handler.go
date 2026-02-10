// Package interest contains the HTTP handlers for the Interest Service.
// It is placed in internal/ because it should only be used within this project.
package interest

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/michelcojocaru/piggybank-interest-service/pkg/models"
)

// Policies stores all interest policies in memory (key = policy ID)
var Policies = map[string]models.InterestPolicy{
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

// HandleHealth checks if the server is running
func HandleHealth(w http.ResponseWriter, r *http.Request) {
	sendJSON(w, http.StatusOK, map[string]string{
		"status":  "healthy",
		"service": "interest-service",
	})
}

// HandlePolicies handles GET (list all) and POST (create) for /api/v1/policies
func HandlePolicies(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case "GET":
		// Return all policies as a list
		allPolicies := make([]models.InterestPolicy, 0)
		for _, p := range Policies {
			allPolicies = append(allPolicies, p)
		}
		sendJSON(w, http.StatusOK, allPolicies)

	case "POST":
		// Create a new policy
		var newPolicy models.InterestPolicy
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
		if _, exists := Policies[newPolicy.ID]; exists {
			sendError(w, http.StatusConflict, "Policy already exists")
			return
		}

		// Save the new policy
		Policies[newPolicy.ID] = newPolicy
		sendJSON(w, http.StatusCreated, newPolicy)

	default:
		sendError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

// HandlePolicyByID handles GET, PUT, DELETE for /api/v1/policies/{id}
func HandlePolicyByID(w http.ResponseWriter, r *http.Request) {
	// Extract the policy ID from the URL path
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/policies/")

	if id == "" {
		sendError(w, http.StatusBadRequest, "Policy ID is required")
		return
	}

	switch r.Method {
	case "GET":
		// Return a single policy by ID
		policy, exists := Policies[id]
		if !exists {
			sendError(w, http.StatusNotFound, "Policy not found")
			return
		}
		sendJSON(w, http.StatusOK, policy)

	case "PUT":
		// Update an existing policy
		if _, exists := Policies[id]; !exists {
			sendError(w, http.StatusNotFound, "Policy not found")
			return
		}

		var updatedPolicy models.InterestPolicy
		err := json.NewDecoder(r.Body).Decode(&updatedPolicy)
		if err != nil {
			sendError(w, http.StatusBadRequest, "Invalid JSON: "+err.Error())
			return
		}

		// Keep the ID from the URL
		updatedPolicy.ID = id
		Policies[id] = updatedPolicy
		sendJSON(w, http.StatusOK, updatedPolicy)

	case "DELETE":
		// Delete a policy
		if _, exists := Policies[id]; !exists {
			sendError(w, http.StatusNotFound, "Policy not found")
			return
		}

		delete(Policies, id)
		w.WriteHeader(http.StatusNoContent) // 204 - success with no content

	default:
		sendError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

// HandleCalculate calculates interest for a given account and policy
func HandleCalculate(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		sendError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var req models.InterestCalculationRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		sendError(w, http.StatusBadRequest, "Invalid JSON: "+err.Error())
		return
	}

	// Find the policy
	policy, exists := Policies[req.PolicyID]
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

	response := models.InterestCalculationResponse{
		AccountID:      req.AccountID,
		Principal:      req.Balance,
		InterestAmount: interestAmount,
		NewBalance:     req.Balance + interestAmount,
		PolicyApplied:  policy.Name,
		AnnualRate:     policy.Rate,
	}

	sendJSON(w, http.StatusOK, response)
}
