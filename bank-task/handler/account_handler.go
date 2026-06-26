package handler

import (
	"bank-task/model"
	"bank-task/service"
	"encoding/json"
	"log"
	"net/http"
	"strconv"
)

func CreateAccount(w http.ResponseWriter, r *http.Request) {

	// Method check
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	log.Println("Incoming Create Account Request")

	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json")

	var acc model.Data

	// JSON decode validation
	err := json.NewDecoder(r.Body).Decode(&acc)
	if err != nil {
		log.Println("Invalid request body:", err)
		http.Error(w, "Invalid JSON input", http.StatusBadRequest)
		return
	}

	// Call service
	err = service.CreateAccount(&acc)

	if err != nil {
		log.Println("Error creating account:", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	log.Println("Account Created Successfully")

	// Success response
	response := map[string]interface{}{
		"success": true,
		"message": "Account created successfully",
		"data":    acc,
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Println("Error encoding response:", err)
	}
}

func GetAccounts(w http.ResponseWriter, r *http.Request) {

	// Method check
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	log.Println("Fetch Accounts Request")

	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json")

	// Query params
	typeFilter := r.URL.Query().Get("type")
	sort := r.URL.Query().Get("sort")
	pageStr := r.URL.Query().Get("page")
	limitStr := r.URL.Query().Get("limit")

	page := 1
	limit := 5

	// Page conversion
	if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
		page = p
	} else if pageStr != "" {
		log.Println("Invalid page value, using default")
	}

	// Limit conversion (user controlled)
	if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
		limit = l
	}

	// Max limit protection
	if limit > 50 {
		limit = 50
	}

	// Offset calculation
	offset := (page - 1) * limit

	log.Println("LIMIT RECEIVED FROM FRONTEND:", limit)
	log.Printf("Fetching Accounts | Page=%d | Limit=%d | Offset=%d | Filter=%s | Sort=%s",
		page, limit, offset, typeFilter, sort)

	// Call service
	data, total, err := service.GetAccounts(typeFilter, limit, offset, sort)

	if err != nil {
		log.Println("Error fetching accounts:", err)
		http.Error(w, "Error fetching data", http.StatusInternalServerError)
		return
	}

	log.Printf("Returned %d records", len(data))

	// Total pages calculation
	totalPages := int((total + int64(limit) - 1) / int64(limit))

	// Response
	response := map[string]interface{}{
		"success":     true,
		"page":        page,
		"limit":       limit,
		"total":       total,
		"total_pages": totalPages,
		"data":        data,
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Println("Error encoding response:", err)
	}
}
