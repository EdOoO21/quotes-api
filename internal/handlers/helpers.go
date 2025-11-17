package handlers

import (
	"encoding/json"
	"net/http"
)

func getBody(r *http.Request) (*Frase, error) {
	var body Frase
	err := json.NewDecoder(r.Body).Decode(&body)
	if err != nil {
		return nil, err
	}
	return &body, err
}
