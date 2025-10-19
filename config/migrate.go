package config

import (
	"database/sql"
	"fmt"
	"log"
)

func Migrate(db *sql.DB) {
	ModeQuery := `
	CREATE TABLE IF NOT EXISTS todos (
		id SERIAL PRIMARY KEY,
		name VARCHAR(100) NOT NULL,
		description TEXT NOT NULL,
		checktodo BOOLEAN DEFAULT FALSE,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);
	`

	_, err := db.Exec(ModeQuery)
	if err != nil {
		log.Fatalf("Error creating todos table: %v", err)
	}

	fmt.Println("Table 'todos' created successfully")
}
