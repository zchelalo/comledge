package bootstrap

import (
	"fmt"
	"net/url"
)

func PostgresDSN(cfg Config) (string, error) {
	u := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(cfg.DBUser, cfg.DBPass),
		Host:   fmt.Sprintf("%s:%d", cfg.DBHost, cfg.DBPort),
		Path:   cfg.DBName,
	}

	query := url.Values{}
	sslMode := cfg.DBSSLMode
	if sslMode == "" {
		if cfg.Environment == "production" {
			sslMode = "require"
		} else {
			sslMode = "disable"
		}
	}
	query.Set("sslmode", sslMode)
	if cfg.DBSSLRootCert != "" {
		query.Set("sslrootcert", cfg.DBSSLRootCert)
	}
	u.RawQuery = query.Encode()

	return u.String(), nil
}
