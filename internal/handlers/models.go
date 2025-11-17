package handlers

import "database/sql"

type App struct {
	db                        *sql.DB
	requestsGot, amountFrases int64
}

type Frase struct {
	Text   string `json:"text"`
	Author string `json:"author"`
}
