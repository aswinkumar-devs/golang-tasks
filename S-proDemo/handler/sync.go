package handler

import (
	"encoding/json"
	"net/http"

	"S-proDemo/db"
	"S-proDemo/model"
	"S-proDemo/utils"
)

func SyncHandler(w http.ResponseWriter, r *http.Request) {

	rows, err := db.DB.Query(`
	SELECT marking, question, answer  
	FROM sender
`)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer rows.Close()

	var questions []model.Question

	for rows.Next() {
		var q model.Question

		err := rows.Scan(&q.Marking, &q.Question, &q.Answer)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}

		questions = append(questions, q)
	}

	// Convert to JSON
	jsonData, err := json.Marshal(questions)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	// Encrypt
	encryptedData, err := utils.Encrypt(jsonData)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	// Send response
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"data":"` + encryptedData + `"}`))
}
