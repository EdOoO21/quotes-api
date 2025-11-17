package infrastructure

import "database/sql"

func ConnectToDB(connector string) (*sql.DB, error) {
	db, err := sql.Open("postgres", connector)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	return db, nil
}
