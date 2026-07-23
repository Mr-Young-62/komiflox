package database

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

func Test(db *sql.DB) error {

	var version string

	err := db.QueryRow("SELECT sqlite_version()").Scan(&version)
	if err != nil {
		return err
	}

	fmt.Println("SQLite Version:", version)

	return nil
}
