package controllers

import (
	"encoding/json"
	"net/http"

	"Login-Module/utils"

	"Login-Module/repositories"
	"Login-Module/services"

	"golang.org/x/crypto/bcrypt"
)

type AuthController struct {
	Service services.AuthService
}

type RegisterRequest struct {
	Name            string  `json:"name"`
	Email           string  `json:"email"`
	Password        string  `json:"password"`
	ConfirmPassword string  `json:"confirm_password"` 
	AccountType     string  `json:"account_type"`
	Balance         float64 `json:"balance"`
}

func (c *AuthController) Register(w http.ResponseWriter, r *http.Request) {

	var req RegisterRequest

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		utils.Logger.Println("REGISTER: Invalid request")
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}
	utils.Logger.Println("REGISTER: Email =", req.Email)

	if req.Password != req.ConfirmPassword {
		utils.Logger.Println("REGISTER: Password mismatch")
		http.Error(w, "Passwords do not match", http.StatusBadRequest)
		return
	}

	if req.Email == "" || req.Password == "" || req.Name == "" {
		utils.Logger.Println("REGISTER: Missing fields")
		http.Error(w, "All fields are required", http.StatusBadRequest)
		return
	}

	if req.Balance < 0 {
		http.Error(w, "Invalid balance", http.StatusBadRequest)
		return
	}

	err = c.Service.Register(req.Name, req.Email, req.Password, req.AccountType, req.Balance)
	if err != nil {
		utils.Logger.Println("REGISTER FAILED:", err.Error())
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	utils.Logger.Println("REGISTER SUCCESS:", req.Email)

	w.Write([]byte("User registered successfully"))
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (c *AuthController) Login(w http.ResponseWriter, r *http.Request) {

	var req LoginRequest

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		utils.Logger.Println("LOGIN: Invalid request")
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	token, err := c.Service.Login(req.Email, req.Password)
	if err != nil {
		utils.Logger.Println("LOGIN FAILED:", err.Error())
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	response := map[string]interface{}{
		"token": token,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

type ForgotRequest struct {
	Email string `json:"email"`
}

func (c *AuthController) ForgotPassword(w http.ResponseWriter, r *http.Request) {

	var req ForgotRequest

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		utils.Logger.Println("FORGOT PASSWORD: Invalid request")
		return
	}

	otpService := services.OTPService{
		UserRepo: repositories.UserRepository{},
		OTPRepo:  repositories.OTPRepository{},
	}

	err = otpService.SendOTP(req.Email)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		utils.Logger.Println("FORGOT PASSWORD FAILED:", err.Error())
		return
	}

	utils.Logger.Println("FORGOT PASSWORD SUCCESS: OTP sent to", req.Email)
	w.Write([]byte("OTP sent to email"))
}

type VerifyOTPRequest struct {
	Email string `json:"email"`
	OTP   string `json:"otp"`
}

func (c *AuthController) VerifyOTP(w http.ResponseWriter, r *http.Request) {

	var req VerifyOTPRequest

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		utils.Logger.Println("VERIFY OTP: Invalid request")
		return
	}

	otpService := services.OTPService{
		UserRepo: repositories.UserRepository{},
		OTPRepo:  repositories.OTPRepository{},
	}

	err = otpService.VerifyOTP(req.Email, req.OTP)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		utils.Logger.Println("VERIFY OTP FAILED:", err.Error())
		return
	}
	utils.Logger.Println("VERIFY OTP SUCCESS:", req.Email)
	w.Write([]byte("OTP verified"))
}

type ResetPasswordRequest struct {
	Email       string `json:"email"`
	NewPassword string `json:"new_password"`
}

func (c *AuthController) ResetPassword(w http.ResponseWriter, r *http.Request) {

	var req ResetPasswordRequest

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		utils.Logger.Println("RESET PASSWORD: Invalid request")
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	err = c.Service.ResetPassword(req.Email, req.NewPassword)
	if err != nil {
		utils.Logger.Println("RESET PASSWORD FAILED:", err.Error())
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	utils.Logger.Println("RESET PASSWORD SUCCESS:", req.Email)
	w.Write([]byte("Password reset successful"))
}

func (ac *AuthController) ChangePassword(w http.ResponseWriter, r *http.Request) {

	email := utils.GetEmailFromContext(r)

	if email == "" {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// ===== REQUEST =====
	var req struct {
		OldPassword string `json:"old_password"`
		NewPassword string `json:"new_password"`
	}

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	if req.OldPassword == "" || req.NewPassword == "" {
		http.Error(w, "All fields required", http.StatusBadRequest)
		return
	}

	// ===== GET USER =====
	user, err := ac.Service.UserRepo.FindByEmail(email)
	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	// ===== VERIFY OLD PASSWORD =====
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.OldPassword))
	if err != nil {
		http.Error(w, "Old password incorrect", http.StatusUnauthorized)
		return
	}

	// ===== HASH NEW PASSWORD =====
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)

	// ===== UPDATE PASSWORD =====
	err = ac.Service.UserRepo.UpdatePassword(email, string(hashedPassword))
	if err != nil {
		http.Error(w, "Failed to update password", http.StatusInternalServerError)
		return
	}

	// ===== RESPONSE =====
	w.Write([]byte("Password changed successfully"))
}
