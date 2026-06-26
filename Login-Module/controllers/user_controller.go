package controllers

import (
	"encoding/json"
	"net/http"
	"Login-Module/repositories"
	"Login-Module/utils"
)

type UserController struct {
	UserRepo repositories.UserRepository
}

// GET /profile
func (uc *UserController) Profile(w http.ResponseWriter, r *http.Request) {

	email := utils.GetEmailFromContext(r)

	if email == "" {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	//  Fetch user from DB
	user, err := uc.UserRepo.FindByEmail(email)
	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	// Real response
	response := map[string]interface{}{
		"email":        user.Email,
		"account_type": user.AccountType,
		"balance":      user.Balance,
		"created_at":   user.CreatedAt,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}


func (uc *UserController) Delete(w http.ResponseWriter, r *http.Request) {

	email := utils.GetEmailFromContext(r)

	if email == "" {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// BLOCK MASTER DELETE
	if email == "mass.samalapuram@gmail.com" {
		http.Error(w, "Master account cannot be deleted", http.StatusForbidden)
		return
	}

	err := uc.UserRepo.SoftDeleteByEmail(email)
	if err != nil {
		http.Error(w, "Delete failed", http.StatusInternalServerError)
		return
	}

	w.Write([]byte("Account deleted successfully"))
}


func (uc *UserController) UpdateProfile(w http.ResponseWriter, r *http.Request) {

	email := utils.GetEmailFromContext(r)

	if email == "" {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// ===== REQUEST STRUCT =====
	var req struct {
		AccountType string `json:"account_type"`
	}

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.AccountType == "" {
		http.Error(w, "Account type required", http.StatusBadRequest)
		return
	}

	// ===== UPDATE IN DB =====
	err = uc.UserRepo.UpdateAccountType(email, req.AccountType)
	if err != nil {
		http.Error(w, "Failed to update profile", http.StatusInternalServerError)
		return
	}

	// ===== RESPONSE =====
	response := map[string]interface{}{
		"message": "Profile updated successfully",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
