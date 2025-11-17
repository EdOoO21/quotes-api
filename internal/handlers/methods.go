package handlers

import "database/sql"

func NewApp(db *sql.DB, requestsGot, amountFrases int64) *App {
	return &App{db: db, requestsGot: requestsGot, amountFrases: amountFrases}
}

func (app *App) GetAmountRequests() int64 {
	return app.requestsGot
}

func (app *App) GetAmountFrases() int64 {
	return app.amountFrases
}
