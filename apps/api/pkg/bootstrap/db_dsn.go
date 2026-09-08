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
	if cfg.Environment == "production" {
		query.Set("sslmode", "require")
	} else {
		query.Set("sslmode", "disable")
	}
	u.RawQuery = query.Encode()

	return u.String(), nil
}
