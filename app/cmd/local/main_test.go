package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSegredo(t *testing.T) {
	// cria
	res := httptest.NewRecorder()
	create(res, httptest.NewRequest("POST", "/secret", strings.NewReader(`{"text":"abc"}`)))
	if res.Code != http.StatusCreated {
		t.Fatalf("POST: esperava 201, veio %d", res.Code)
	}
	var criado map[string]string
	json.NewDecoder(res.Body).Decode(&criado)
	id := criado["id"]

	// 1ª leitura: 200 + texto
	res = httptest.NewRecorder()
	read(res, httptest.NewRequest("GET", "/secret?id="+id, nil))
	if res.Code != http.StatusOK || !strings.Contains(res.Body.String(), "abc") {
		t.Fatalf("1º GET: esperava 200 com abc, veio %d %s", res.Code, res.Body)
	}

	// 2ª leitura: 404
	res = httptest.NewRecorder()
	read(res, httptest.NewRequest("GET", "/secret?id="+id, nil))
	if res.Code != http.StatusNotFound {
		t.Fatalf("2º GET: esperava 404, veio %d", res.Code)
	}
}

func TestTextoVazio(t *testing.T) {
	res := httptest.NewRecorder()
	create(res, httptest.NewRequest("POST", "/secret", strings.NewReader(`{"text":""}`)))
	if res.Code != http.StatusBadRequest {
		t.Fatalf("esperava 400, veio %d", res.Code)
	}
}

func TestIdInexistente(t *testing.T) {
	res := httptest.NewRecorder()
	read(res, httptest.NewRequest("GET", "/secret?id=qualquer-coisa", nil))
	if res.Code != http.StatusNotFound {
		t.Fatalf("esperava 404, veio %d", res.Code)
	}
}
