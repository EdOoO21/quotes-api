package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync/atomic"

	_ "github.com/lib/pq"
)

// func (app *App) HandleTest(w http.ResponseWriter, r *http.Request) {
// 	log.Println("got signal")
// }

func (app *App) HandleQuote(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	atomic.AddInt64(&app.requestsGot, 1)
	switch r.Method {
	case http.MethodGet:
		var text, author string
		var id int

		err := app.db.QueryRow(`
		select id, text, author from quotes
		order by random() limit 1`).Scan(&id, &text, &author)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			res := fmt.Sprintf("failed while sending query to database: %v", err)
			log.Print(res)
			json.NewEncoder(w).Encode(map[string]any{
				"error": res,
			})
			return
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{
			"id":     id,
			"text":   text,
			"author": author,
		})
		log.Print(text, " ", author)

	case http.MethodPost:

		if val := r.Header.Get("Content-Type"); val != "application/json" {
			w.WriteHeader(http.StatusBadRequest)
			res := fmt.Sprintf("incorrect Content-Type: %s", val)
			log.Print(res)
			json.NewEncoder(w).Encode(map[string]any{
				"error": res,
			})
			return
		}

		body, err := getBody(r)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			res := fmt.Sprintf("error while decoding body of request: %v", err)
			log.Print(res)
			json.NewEncoder(w).Encode(map[string]any{
				"error": res,
			})
			return
		}

		var id int
		err = app.db.QueryRow(`insert into quotes (text, author) values ($1, $2) returning id`, body.Text, body.Author).Scan(&id)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			res := fmt.Sprintf("failed while sending query to database: %v", err)
			log.Print(res)
			json.NewEncoder(w).Encode(map[string]any{
				"error": res,
			})
			return
		}

		w.WriteHeader(http.StatusCreated)
		atomic.AddInt64(&app.amountFrases, 1)
		log.Print("string added")
		json.NewEncoder(w).Encode(map[string]any{
			"id":     id,
			"text":   body.Text,
			"author": body.Author,
			"status": "added",
		})
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
		log.Printf("incorrect method: it is only GET and POST")
		json.NewEncoder(w).Encode(map[string]any{
			"error": "incorrect method: it is only GET and POST",
		})
	}
}
