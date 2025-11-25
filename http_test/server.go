package main

import (
	"encoding/json"
	"net/http"
)

func GreetingHandler(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")

	w.Header().Set("Content-Type", "application/json")

	resp := map[string]string{
		"greeting": "Hello, " + name,
	}

	json.NewEncoder(w).Encode(resp)
}

func main() {
	http.HandleFunc("/greet", GreetingHandler)
	http.ListenAndServe(":8080", nil)
}
