package main

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/http"
)

var (
	segredo = map[string]string{}
	//mutex   = sync.Mutex
)

func main() {

	http.HandleFunc("POST /secret", create)
	//http.HandleFunc("GET /secret", read)
	fmt.Println("Server is running on port 8080")
	http.ListenAndServe(":8080", nil)

}

func create(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Text string
	}
	json.NewDecoder(r.Body).Decode(&body) //ler o json

	id := rand.Text()

	//mutex.Lock()
	//secret[id] = body.Text
	//mutex.Unlock()

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"id": id})
}
