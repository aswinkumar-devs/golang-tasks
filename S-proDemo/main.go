package main

import (
	"log"
	"net/http"

	"S-proDemo/db"
	"S-proDemo/handler"
	"time"
)

func main() {

	db.Connect()

	http.HandleFunc("/sync", handler.SyncHandler)

	http.HandleFunc("/receiver-sync", func(w http.ResponseWriter, r *http.Request) {
		err := handler.ReceiverSync()
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		w.Write([]byte("Sync Done"))
	})

	go func() {
		for {
			err := handler.ReceiverSync()
			if err != nil {
				log.Println("Sync Error:", err)
			} else {
				log.Println("Sync Success")
			}

			time.Sleep(10 * time.Second)
		}
	}()

	log.Println(" Server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
