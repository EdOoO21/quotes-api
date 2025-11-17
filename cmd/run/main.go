package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	hs "github.com/EdOoO21/quotes-api/internal/handlers"
	inf "github.com/EdOoO21/quotes-api/internal/infrastructure"
)

func main() {
	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")
	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")
	dbSSLMode := os.Getenv("DB_SSLMODE")

	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		dbHost, dbPort, dbUser, dbPassword, dbName, dbSSLMode)

	db, err := inf.ConnectToDB(connStr)
	errorCheck(err)
	defer db.Close()

	log.Printf("connected to db")

	var amount int64
	err = db.QueryRow(`
	select count(*) from quotes`).Scan(&amount)
	errorCheck(err)

	app := hs.NewApp(db, 0, amount)

	// http.HandleFunc("/test", app.HandleTest)
	http.HandleFunc("/quote", app.HandleQuote)

	start := time.Now()
	// горутина с метриками
	go func() {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			log.Printf("Statistics:\n\tamount of requests: %v\n\tamount of frases in database: %v\n\ttime from starting passed: %v",
				app.GetAmountRequests(), app.GetAmountFrases(), time.Since(start))
		}
	}()

	err = http.ListenAndServe(":8080", nil)
	errorCheck(err)
}

func errorCheck(err error) {
	if err != nil {
		log.Print(err)
		os.Exit(1)
	}
}
