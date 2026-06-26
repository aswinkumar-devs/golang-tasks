package handler

import (
	"encoding/json"
	"net/http"
	"raw-query/repository"
)

func CreateAccount(w http.ResponseWriter, r *http.Request) {
	var data struct {
		Name    string
		Balance float64
	}

	json.NewDecoder(r.Body).Decode(&data)

	err := repository.CreateAccount(data.Name, data.Balance)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	w.Write([]byte("Account Created"))
}

func GetAccount(w http.ResponseWriter, r *http.Request) {

	accounts, err := repository.GetAccount()
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	json.NewEncoder(w).Encode(accounts)

}
