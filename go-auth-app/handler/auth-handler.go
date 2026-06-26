package handler

import (
	"encoding/json"
	"net/http"

	"go-auth-app/model"
	"go-auth-app/utils"
)

var users = []model.Employee{
	{Username: "admin", Password: "1234", Role: "admin"},
	{Username: "user", Password: "1234", Role: "user"},
}

func Login(w http.ResponseWriter, r *http.Request) {
	var input model.Employee
	json.NewDecoder(r.Body).Decode(&input)

	for _, u := range users {
		if u.Username == input.Username && u.Password == input.Password {

			token, _ := utils.GenerateToken(u.Username, u.Role)

			json.NewEncoder(w).Encode(map[string]string{
				"token": token,
			})
			return
		}
	}

	http.Error(w, "Invalid credentials", http.StatusUnauthorized)
}

func UserDashboard(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Welcome User Dashboard"))
}

func AdminDashboard(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Welcome Admin Dashboard"))
}
