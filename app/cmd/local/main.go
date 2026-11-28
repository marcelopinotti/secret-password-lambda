package main

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
)

var (
	secret = map[string]string{}
	mutex  = sync.Mutex{}
)

func main() {

	http.HandleFunc("POST /secret", create)
	http.HandleFunc("GET /secret", read)
	fmt.Println("Server is running on port 8080")
	http.ListenAndServe(":8080", nil)

}

func create(res http.ResponseWriter, req *http.Request) {
	var body struct {
		Text string
	}
	json.NewDecoder(req.Body).Decode(&body) //ler o json

	if body.Text == "" || len(body.Text) > 10000 {
		writeError(res, http.StatusBadRequest)
		return
	}

	id := rand.Text()

	mutex.Lock()
	secret[id] = body.Text
	mutex.Unlock()

	res.WriteHeader(http.StatusCreated)
	json.NewEncoder(res).Encode(map[string]string{"id": id})
}

func read(res http.ResponseWriter, req *http.Request) {
	id := req.URL.Query().Get("id")

	mutex.Lock()
	text, ok := secret[id]
	delete(secret, id) // lê e apaga junto: só funciona uma vez
	mutex.Unlock()

	if !ok {
		writeError(res, http.StatusNotFound)
		return
	}

	res.WriteHeader(http.StatusOK)
	json.NewEncoder(res).Encode(map[string]string{"text": text})
}

func writeError(res http.ResponseWriter, status int) {
	message := "Erro do sistema"
	if status == http.StatusNotFound {
		message = "Não foi encontrado"
	}
	if status == http.StatusBadRequest {
		message = "text vazio ou maior que 10.000 caracteres"
	}

	res.Header().Set("Content-Type", "application/json")
	res.WriteHeader(status)
	json.NewEncoder(res).Encode(map[string]string{"error": message})
}
