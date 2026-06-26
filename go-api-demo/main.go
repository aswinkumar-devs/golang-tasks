package main

import (
	"fmt"
	"net/http"
	"encoding/json"
)

type request struct{
	Name string `json:"name"`
}

type responce struct{
	Message string `json:"message"`
}

func helloHandler(w http.ResponseWriter,r *http.Request)  {
	fmt.Fprintln(w,"GO API")
}

func postHandler(w http.ResponseWriter,r *http.Request)  {
	if r.Method != http.MethodPost {
		http.Error(w, "only Post Method", http.StatusMethodNotAllowed)
		return
	}
}

var req Request
err :=  json.NewDecoder(r.Body).Decode(&req)
if err!= nil {
	http.Error(w,"Invalid json", http.StatusBadRequest)
	return
}

resp := Responce{
	Message : "Hello" + req.Name,
}

w.Header().Set("Content-Type", "application/json")

json.NewEecoder(w).Encode(resp)



func main() {
	
}