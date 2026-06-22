package database

import (
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"sort"
)

//go:embed migrations/*.sql
var migrationFS embed.FS

func RunMigrations(db *sql.DB) error {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version VARCHAR(255) PRIMARY KEY,
			applied_at TIMESTAMP DEFAULT NOW()
		)
	`)
	if err != nil {
		return err
	}
	applied, err := getAppliedMigrations(db)
	if err != nil {
		return err
	}
	files, err := fs.ReadDir(
		migrationFS,
		"migrations",
	)
	if err != nil {
		return err
	}
	var migrationNames []string
	for _, file := range files {
		if file.IsDir() {
			continue
		}
		migrationNames = append(
			migrationNames,
			file.Name(),
		)
	}
	sort.Strings(migrationNames)
	for _, migration := range migrationNames {
		if applied[migration] {
			continue
		}
		content, err := migrationFS.ReadFile(
			"migrations/" + migration,
		)
		if err != nil {
			return err
		}
		tx, err := db.Begin()
		if err != nil {
			return err
		}
		_, err = tx.Exec(string(content))
		if err != nil {
			tx.Rollback()
			fmt.Println("FAILED MIGRATION:", migration)
			fmt.Println(string(content))
			return fmt.Errorf(
				"[%s]\n%s\nERROR: %w",
				migration,
				string(content),
				err,
			)
		}
		_, err = tx.Exec(`
			INSERT INTO schema_migrations(version)
			VALUES($1)
		`, migration)
		if err != nil {
			tx.Rollback()
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
		fmt.Printf(
			"[MIGRATION] Applied %s\n",
			migration,
		)
	}
	return nil
}
func getAppliedMigrations(
	db *sql.DB,
) (map[string]bool, error) {
	rows, err := db.Query(`
		SELECT version
		FROM schema_migrations
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	applied := make(map[string]bool)
	for rows.Next() {
		var version string
		if err := rows.Scan(&version); err != nil {
			return nil, err
		}
		applied[version] = true
	}
	return applied, nil
}
