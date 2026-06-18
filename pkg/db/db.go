package db

import (
	"database/sql"
	"os"

	_ "modernc.org/sqlite"
)

var DB *sql.DB

func Init(dbFile string) error {
	_, err := os.Stat(dbFile)
	needInit := err != nil

	db, err := sql.Open("sqlite", dbFile)
	if err != nil {
		return err
	}
	DB = db

	if needInit {
		if err := createSchema(); err != nil {
			_ = db.Close() // закрываем при ошибке
			return err
		}
	}
	return nil
}

func createSchema() error {
	schema := `
    CREATE TABLE scheduler (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        date CHAR(8) NOT NULL DEFAULT '',
        title VARCHAR(255) NOT NULL,
        comment TEXT,
        repeat VARCHAR(128) NOT NULL DEFAULT ''
    );
    CREATE INDEX idx_date ON scheduler(date);
    `
	_, err := DB.Exec(schema)
	return err
}

func Close() error {
	if DB != nil {
		return DB.Close()
	}
	return nil
}
