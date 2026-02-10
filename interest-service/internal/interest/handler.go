// Package interest contains the HTTP handlers for the Interest Service.
// It is placed in internal/ because it should only be used within this project.
package interest

import (
	"encoding/json"
	"net/http"
	"strings"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	"github.com/michelcojocaru/piggybank-interest-service/pkg/models"
)

// tracer is the OpenTelemetry tracer used by all handlers
var tracer = otel.Tracer("interest-service/handlers")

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
	ctx := r.Context()
	span := trace.SpanFromContext(ctx)
	span.SetAttributes(attribute.String("health.status", "healthy"))

	sendJSON(w, http.StatusOK, map[string]string{
		"status":  "healthy",
		"service": "interest-service",
	})
}

// HandlePolicies handles GET (list all) and POST (create) for /api/v1/policies
func HandlePolicies(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	switch r.Method {
	case "GET":
		// Return all policies as a list
		_, span := tracer.Start(ctx, "db.query.policies.list")
		allPolicies := make([]models.InterestPolicy, 0)
		for _, p := range Policies {
			allPolicies = append(allPolicies, p)
		}
		span.SetAttributes(attribute.Int("db.result_count", len(allPolicies)))
		span.End()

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
		_, span := tracer.Start(ctx, "db.insert.policy")
		span.SetAttributes(attribute.String("policy.id", newPolicy.ID))
		Policies[newPolicy.ID] = newPolicy
		span.End()

		sendJSON(w, http.StatusCreated, newPolicy)

	default:
		sendError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

// HandlePolicyByID handles GET, PUT, DELETE for /api/v1/policies/{id}
func HandlePolicyByID(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	// Extract the policy ID from the URL path
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/policies/")

	if id == "" {
		sendError(w, http.StatusBadRequest, "Policy ID is required")
		return
	}

	// Add policy ID to parent span
	span := trace.SpanFromContext(ctx)
	span.SetAttributes(attribute.String("policy.id", id))

	switch r.Method {
	case "GET":
		// Return a single policy by ID
		_, dbSpan := tracer.Start(ctx, "db.query.policy.byId")
		policy, exists := Policies[id]
		dbSpan.SetAttributes(attribute.Bool("db.found", exists))
		dbSpan.End()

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
		_, dbSpan := tracer.Start(ctx, "db.update.policy")
		updatedPolicy.ID = id
		Policies[id] = updatedPolicy
		dbSpan.SetAttributes(attribute.String("policy.id", id))
		dbSpan.End()

		sendJSON(w, http.StatusOK, updatedPolicy)

	case "DELETE":
		// Delete a policy
		if _, exists := Policies[id]; !exists {
			sendError(w, http.StatusNotFound, "Policy not found")
			return
		}

		_, dbSpan := tracer.Start(ctx, "db.delete.policy")
		delete(Policies, id)
		dbSpan.SetAttributes(attribute.String("policy.id", id))
		dbSpan.End()

		w.WriteHeader(http.StatusNoContent) // 204 - success with no content

	default:
		sendError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

// HandleCalculate calculates interest for a given account and policy
func HandleCalculate(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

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

	// Add request attributes to parent span
	span := trace.SpanFromContext(ctx)
	span.SetAttributes(
		attribute.String("calc.account_id", req.AccountID),
		attribute.String("calc.policy_id", req.PolicyID),
		attribute.Float64("calc.balance", req.Balance),
		attribute.Int("calc.days", req.Days),
	)

	// Find the policy
	_, dbSpan := tracer.Start(ctx, "db.query.policy.forCalc")
	policy, exists := Policies[req.PolicyID]
	dbSpan.SetAttributes(attribute.Bool("db.found", exists))
	dbSpan.End()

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
	_, calcSpan := tracer.Start(ctx, "business.calculateInterest")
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
	calcSpan.SetAttributes(
		attribute.Float64("calc.interest_amount", interestAmount),
		attribute.Float64("calc.new_balance", response.NewBalance),
		attribute.String("calc.policy_applied", policy.Name),
	)
	calcSpan.End()

	sendJSON(w, http.StatusOK, response)
}
