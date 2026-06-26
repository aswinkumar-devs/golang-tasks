package router

import (
	"bank-app/model"
	"bank-app/service"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

func RegisterRouters(r *mux.Router) {

	r.HandleFunc("/accounts", CreateAccount).Methods("POST")
	r.HandleFunc("/accounts", GetAccounts).Methods("GET")
	r.HandleFunc("/accounts/{id}", GetAccountByID).Methods("GET")
	r.HandleFunc("/accounts/{id}", UpdateAccount).Methods("PUT")
	r.HandleFunc("/accounts/{id}/deactivate", DeactivateAccount).Methods("PATCH")

}

// Create
func CreateAccount(w http.ResponseWriter, r *http.Request) {
	var acc model.Account
	json.NewDecoder(r.Body).Decode(&acc)

	if err := service.ValidateAccount(acc); err != nil {
		json.NewEncoder(w).Encode(model.Response{
			Status:  "error",
			Message: err.Error(),
		})
		return
	}

	err := service.CreateAccount(&acc)
	if err != nil {

		json.NewEncoder(w).Encode(model.Response{
			Status:  "error",
			Message: err.Error(),
		})
		return
	}

	if err != nil {
		json.NewEncoder(w).Encode(model.Response{
			Status:  "error",
			Message: "Failed to create account",
		})
		return
	}

	json.NewEncoder(w).Encode(model.Response{
		Status:  "success",
		Message: "Account created",
		Data:    acc,
	})
}

// Read all
func GetAccounts(w http.ResponseWriter, r *http.Request) {
	accounts, err := service.GetAccounts()

	if err != nil {
		json.NewEncoder(w).Encode(model.Response{
			Status:  "error",
			Message: "Failed to fetch accounts",
		})
		return
	}

	json.NewEncoder(w).Encode(model.Response{
		Status:  "success",
		Message: "Accounts fetched",
		Data:    accounts,
	})
}

// Read One
func GetAccountByID(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, _ := strconv.Atoi(params["id"])

	account, err := service.GetAccountByID(uint(id))
	if err != nil {
		http.Error(w, "Not Found", 404)
		return
	}

	json.NewEncoder(w).Encode(account)
}

// Update
func UpdateAccount(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, _ := strconv.Atoi(params["id"])

	var acc model.Account
	json.NewDecoder(r.Body).Decode(&acc)

	fmt.Println("Received Data:", acc)
	if err := service.ValidateAccount(acc); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}

	service.UpdateAccount(uint(id), acc)
	w.Write([]byte("Uploaded"))

}

// Deactivate

func DeactivateAccount(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, _ := strconv.Atoi(params["id"])

	err := service.DeactivateAccount(uint(id))
	if err != nil {
		json.NewEncoder(w).Encode(model.Response{
			Status:  "error",
			Message: "Failed to deactivate",
		})
		return
	}

	json.NewEncoder(w).Encode(model.Response{
		Status:  "success",
		Message: "Account Deactivated",
	})
}
