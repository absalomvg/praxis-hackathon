package database

import (
	"database/sql"
	"fmt"
	"time"
)

// Executor is what a migration step may use: both *sql.DB and *sql.Tx satisfy it.
type Executor interface {
	Exec(query string, args ...any) (sql.Result, error)
	Query(query string, args ...any) (*sql.Rows, error)
	QueryRow(query string, args ...any) *sql.Row
}

// Migration is one schema change of a module. Statements run first, then Apply.
// Versions start at 1 and grow by one; each runs once per database, in a transaction.
type Migration struct {
	Version    int
	Name       string
	Statements []string
	Apply      func(Executor) error
}

const migrationsTable = `CREATE TABLE IF NOT EXISTS schema_migrations (
	module     TEXT NOT NULL,
	version    INTEGER NOT NULL,
	name       TEXT NOT NULL,
	applied_at TEXT NOT NULL,
	PRIMARY KEY (module, version))`

// Migrate applies the pending migrations of module in order. Each module keeps its own
// version line in schema_migrations, so modules sharing a database file don't collide.
func Migrate(db *sql.DB, module string, migrations []Migration) error {
	for index, migration := range migrations {
		if migration.Version != index+1 {
			return fmt.Errorf("migrate %s: version %d at position %d, want %d", module, migration.Version, index, index+1)
		}
	}
	if _, err := db.Exec(migrationsTable); err != nil {
		return fmt.Errorf("migrate %s: %w", module, err)
	}
	var current int
	if err := db.QueryRow(`SELECT COALESCE(MAX(version), 0) FROM schema_migrations WHERE module = ?`, module).Scan(&current); err != nil {
		return fmt.Errorf("migrate %s: %w", module, err)
	}
	if current > len(migrations) {
		return fmt.Errorf("migrate %s: database is at version %d but this build only knows %d", module, current, len(migrations))
	}
	for _, migration := range migrations[current:] {
		if err := apply(db, module, migration); err != nil {
			return fmt.Errorf("migrate %s to %d (%s): %w", module, migration.Version, migration.Name, err)
		}
	}
	return nil
}

func apply(db *sql.DB, module string, migration Migration) error {
	transaction, err := db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = transaction.Rollback() }()
	for _, statement := range migration.Statements {
		if _, err := transaction.Exec(statement); err != nil {
			return err
		}
	}
	if migration.Apply != nil {
		if err := migration.Apply(transaction); err != nil {
			return err
		}
	}
	if _, err := transaction.Exec(
		`INSERT INTO schema_migrations (module, version, name, applied_at) VALUES (?, ?, ?, ?)`,
		module, migration.Version, migration.Name, time.Now().UTC().Format(time.RFC3339Nano),
	); err != nil {
		return err
	}
	return transaction.Commit()
}

// AddColumnIfMissing adds a column unless it already exists. Use it in a module's first
// migration so databases created before migrations existed converge to the same schema.
func AddColumnIfMissing(executor Executor, table, column, definition string) error {
	present, err := hasColumn(executor, table, column)
	if err != nil || present {
		return err
	}
	_, err = executor.Exec(`ALTER TABLE ` + table + ` ADD COLUMN ` + column + ` ` + definition)
	return err
}

func hasColumn(executor Executor, table, column string) (bool, error) {
	rows, err := executor.Query(`SELECT name FROM pragma_table_info(?)`, table)
	if err != nil {
		return false, err
	}
	defer rows.Close()
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return false, err
		}
		if name == column {
			return true, nil
		}
	}
	return false, rows.Err()
}
