package bootstrap

import (
	"net/url"
	"testing"
)

func TestPostgresDSNSSLMode(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		config      Config
		wantSSLMode string
		wantRoot    string
	}{
		{
			name: "production defaults to require",
			config: Config{
				Environment: "production",
				DBUser:      "comledge_app",
				DBPass:      "secret",
				DBHost:      "127.0.0.1",
				DBPort:      5432,
				DBName:      "comledge",
			},
			wantSSLMode: "require",
		},
		{
			name: "development defaults to disable",
			config: Config{
				Environment: "development",
				DBUser:      "postgres",
				DBPass:      "postgres",
				DBHost:      "db",
				DBPort:      5432,
				DBName:      "comledge",
			},
			wantSSLMode: "disable",
		},
		{
			name: "explicit sslmode wins in production",
			config: Config{
				Environment: "production",
				DBUser:      "comledge_app",
				DBPass:      "secret",
				DBHost:      "127.0.0.1",
				DBPort:      5432,
				DBName:      "comledge",
				DBSSLMode:   "disable",
			},
			wantSSLMode: "disable",
		},
		{
			name: "verify-full includes the root certificate",
			config: Config{
				Environment:   "production",
				DBUser:        "comledge_app",
				DBPass:        "secret",
				DBHost:        "rds.example.com",
				DBPort:        5432,
				DBName:        "comledge",
				DBSSLMode:     "verify-full",
				DBSSLRootCert: "/etc/comledge/rds-ca.pem",
			},
			wantSSLMode: "verify-full",
			wantRoot:    "/etc/comledge/rds-ca.pem",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			dsn, err := PostgresDSN(test.config)
			if err != nil {
				t.Fatalf("PostgresDSN returned error: %v", err)
			}

			parsed, err := url.Parse(dsn)
			if err != nil {
				t.Fatalf("invalid DSN %q: %v", dsn, err)
			}

			query := parsed.Query()
			if got := query.Get("sslmode"); got != test.wantSSLMode {
				t.Fatalf("sslmode = %q, want %q", got, test.wantSSLMode)
			}
			if got := query.Get("sslrootcert"); got != test.wantRoot {
				t.Fatalf("sslrootcert = %q, want %q", got, test.wantRoot)
			}
		})
	}
}
