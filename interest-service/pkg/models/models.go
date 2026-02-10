// Package models contains the data structures used by the Interest Service.
// These are placed in pkg/ because they could be reused by other services.
package models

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
