package controllers

import (
	"Login-Module/utils"
	"encoding/json"
	"net/http"

	"Login-Module/services"
	"fmt"
)

type AdminController struct {
	Service services.AdminService
}

type TargetRequest struct {
	Email string `json:"email"`
}

// DELETE USER
func (c *AdminController) DeleteUser(w http.ResponseWriter, r *http.Request) {

	adminEmail := utils.GetEmailFromContext(r)

	var req TargetRequest
	json.NewDecoder(r.Body).Decode(&req)

	err := c.Service.DeleteUser(adminEmail, req.Email)
	if err != nil {
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}

	w.Write([]byte("User deleted"))
}

// Get Users
func (c *AdminController) GetUsers(w http.ResponseWriter, r *http.Request) {

	adminEmail := utils.GetEmailFromContext(r)

	query := r.URL.Query()

	limit := int64(5)
	skip := int64(0)

	if l := query.Get("limit"); l != "" {
		fmt.Sscanf(l, "%d", &limit)
	}

	if s := query.Get("skip"); s != "" {
		fmt.Sscanf(s, "%d", &skip)
	}

	var active *bool
	if a := query.Get("active"); a != "" {
		val := a == "true"
		active = &val
	}

	users, err := c.Service.GetAllUsers(adminEmail, limit, skip, active)
	if err != nil {
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}

	// Hide passwords
	for i := range users {
		users[i].Password = ""
		users[i].PasswordHistory = nil
	}

	json.NewEncoder(w).Encode(users)
}

// DEACTIVATE USER
func (ac *AdminController) DeactivateUser(w http.ResponseWriter, r *http.Request) {

	// Get logged-in user
	requesterEmail := utils.GetEmailFromContext(r)

	// Allow ONLY master account
	isMaster, _ := ac.Service.UserRepo.IsMaster(requesterEmail)
	if !isMaster {
		http.Error(w, "Only master allowed", http.StatusForbidden)
		return
	}

	// ===== Request Body =====
	var req struct {
		Email string `json:"email"`
	}

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil || req.Email == "" {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	//  Prevent master from deactivating himself
	// if req.Email == "mass.samalapuram@gmail.com" {
	// 	http.Error(w, "Cannot deactivate master account", http.StatusForbidden)
	// 	return
	// }

	isTargetMaster, _ := ac.Service.UserRepo.IsMaster(req.Email)
	if isTargetMaster {
		http.Error(w, "Cannot deactivate master account", http.StatusForbidden)
		return
	}
	// ===== Call Service =====
	err = ac.Service.DeactivateUser(requesterEmail, req.Email)
	if err != nil {
		http.Error(w, "Failed to deactivate user", http.StatusInternalServerError)
		return
	}

	w.Write([]byte("User deactivated successfully"))
}
