package database

import (
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"time"

	"github.com/tursodatabase/libsql-client-go/libsql"
)

// OpenLibSQL opens a remote libSQL database. raw is a libsql://, https://, or wss:// URL.
// An auth token in the URL is moved to the driver option. TURSO_AUTH_TOKEN fills it in when
// the URL does not carry one. Local files and tests keep using OpenSQLite.
func OpenLibSQL(raw string) (*sql.DB, error) {
	parsed, err := url.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("parse DATABASE_URL: %w", err)
	}
	if parsed.Scheme == "" || parsed.Host == "" {
		return nil, fmt.Errorf("DATABASE_URL must be a libsql:// or https:// URL")
	}
	query := parsed.Query()
	token := firstToken(query.Get("authToken"), query.Get("auth_token"), query.Get("jwt"), os.Getenv("TURSO_AUTH_TOKEN"))
	query.Del("authToken")
	query.Del("auth_token")
	query.Del("jwt")
	parsed.RawQuery = query.Encode()

	options := make([]libsql.Option, 0, 1)
	if token != "" {
		options = append(options, libsql.WithAuthToken(token))
	}
	connector, err := libsql.NewConnector(parsed.String(), options...)
	if err != nil {
		return nil, fmt.Errorf("open libsql: %w", err)
	}
	db := sql.OpenDB(connector)
	// hranaV2 over HTTP pools TCP/TLS via http.DefaultClient, while pooling
	// driver.Conn instances can reuse connections whose remote Hrana stream
	// expired or closed (libsql-client-go ResetSession does not clear
	// streamClosed). Disabling idle driver conns avoids stale-stream 500s
	// under concurrent dashboard requests with zero extra TLS handshakes.
	db.SetMaxOpenConns(20)
	db.SetMaxIdleConns(0)
	db.SetConnMaxLifetime(30 * time.Second)
	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("open libsql %s: %w", parsed.Host, err)
	}
	if _, err := db.Exec("PRAGMA foreign_keys = ON"); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("enable foreign keys: %w", err)
	}
	return db, nil
}

func firstToken(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}
