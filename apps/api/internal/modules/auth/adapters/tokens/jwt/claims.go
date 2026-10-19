package jwt

import jwtlib "github.com/golang-jwt/jwt/v5"

type claims struct {
	jwtlib.RegisteredClaims
	CredentialVersion int64 `json:"cv,omitempty"`
}
