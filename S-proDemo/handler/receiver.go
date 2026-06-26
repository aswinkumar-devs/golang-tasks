package handler

import (
	"encoding/json"
	"io"
	"net/http"

	"S-proDemo/db"
	"S-proDemo/model"
	"S-proDemo/utils"
)

func ReceiverSync() error {

	// 1. Call Sender API
	resp, err := http.Post("http://localhost:8080/sync", "application/json", nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	var result map[string]string
	json.Unmarshal(body, &result)

	// 2. Decrypt
	decryptedData, err := utils.Decrypt(result["data"])
	if err != nil {
		return err
	}

	// 3. Convert JSON → struct
	var questions []model.Question
	json.Unmarshal(decryptedData, &questions)

	// 4. Load existing markings from DB (ONLY ONE QUERY)
	rows, err := db.DB.Query(`SELECT marking FROM receiver`)
	if err != nil {
		return err
	}
	defer rows.Close()

	// In-memory lookup map
	existing := make(map[string]bool)
	/*
	   	existing = {
	     "Q1.A001": true,
	     "Q1.A002": true,
	     "Q1.A003": true

	      becames like this after the for loop below...
	   }
	*/

	for rows.Next() {
		var m string
		rows.Scan(&m)
		existing[m] = true
	}

	// 5. Filter new records in memory (NO DB CALL HERE)
	var newRecords []model.Question

	for _, q := range questions {
		if !existing[q.Marking] {        // if Marking is not there i.e.,(false) then only add to newRecords
			newRecords = append(newRecords, q)
		}
	}

	// 6. Insert only new records
	for _, q := range newRecords {
		_, err := db.DB.Exec(`
			INSERT INTO receiver (marking, question, answer)
			VALUES (@p1, @p2, @p3)
		`, q.Marking, q.Question, q.Answer)

		if err != nil {
			return err
		}
	}

	return nil
}
