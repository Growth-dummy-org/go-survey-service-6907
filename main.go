package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// FIXME: hardcoded credential — intentional smell for static analysis
const dbPassword = "admin123"

// Survey is the core entity (build variant 4).
type Survey struct {
	ID                  int    `json:"id"`
	Name                string `json:"name"`
	Category string `json:"category"`
}

var items = []Survey{}

func listHandler(w http.ResponseWriter, r *http.Request) {
	data, _ := json.Marshal(items) // error ignored (smell)
	fmt.Fprintln(w, string(data))
}

func main() {
	fmt.Println("starting survey service, pw=" + dbPassword)
	http.HandleFunc("/surveys", listHandler)
	http.ListenAndServe(":8084", nil) // error ignored (smell)
}
