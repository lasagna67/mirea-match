package postgres

import (
	"net"
	"net/url"
)

// ConnectionURL builds a PostgreSQL DSN and escapes credentials and the database name.
func ConnectionURL(host, port, user, password, database, sslMode string) string {
	conn := url.URL{
		Scheme:  "postgres",
		Host:    net.JoinHostPort(host, port),
		User:    url.UserPassword(user, password),
		Path:    "/" + database,
		RawPath: "/" + url.PathEscape(database),
	}
	if sslMode != "" {
		conn.RawQuery = url.Values{"sslmode": {sslMode}}.Encode()
	}
	return conn.String()
}
