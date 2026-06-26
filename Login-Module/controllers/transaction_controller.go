package controllers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"Login-Module/services"
	"Login-Module/utils"
)

type TransactionController struct {
	Service services.TransactionService
}

type TransferRequest struct {
	ToEmail string  `json:"to_email"`
	Amount  float64 `json:"amount"`
}

func (c *TransactionController) Transfer(w http.ResponseWriter, r *http.Request) {

	var req TransferRequest

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		utils.Logger.Println("TRANSFER: Invalid request")
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	fromEmail := utils.GetEmailFromContext(r)

	// Validation
	if fromEmail == "" || req.ToEmail == "" || req.Amount <= 0 {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	if fromEmail == req.ToEmail {
		http.Error(w, "Cannot transfer to same account", http.StatusBadRequest)
		return
	}

	err = c.Service.Transfer(fromEmail, req.ToEmail, req.Amount)
	if err != nil {
		utils.Logger.Println("TRANSFER FAILED:", err.Error())
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	utils.Logger.Println("TRANSFER SUCCESS:", fromEmail, "->", req.ToEmail)

	w.Write([]byte("Transfer successful"))
}

func (tc *TransactionController) History(w http.ResponseWriter, r *http.Request) {

	email := utils.GetEmailFromContext(r)
	if email == "" {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// ===== QUERY PARAMS =====
	pageStr := r.URL.Query().Get("page")
	limitStr := r.URL.Query().Get("limit")

	page := 1
	limit := 5

	if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
		page = p
	}

	if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
		limit = l
	}

	skip := (page - 1) * limit

	// ===== FETCH DATA =====
	transactions, err := tc.Service.TxRepo.GetPaginated(email, limit, skip)
	if err != nil {
		http.Error(w, "Failed to fetch transactions", http.StatusInternalServerError)
		return
	}

	// ===== RESPONSE =====
	response := map[string]interface{}{
		"page":         page,
		"limit":        limit,
		"transactions": transactions,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
