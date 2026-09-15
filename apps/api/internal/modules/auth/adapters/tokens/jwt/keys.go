package jwt

import (
	"crypto/rsa"
	"fmt"
	"os"

	jwtlib "github.com/golang-jwt/jwt/v5"
)

type Keys struct {
	AccessPrivate  *rsa.PrivateKey
	AccessPublic   *rsa.PublicKey
	RefreshPrivate *rsa.PrivateKey
}

type KeyPaths struct {
	AccessPrivatePath  string
	AccessPublicPath   string
	RefreshPrivatePath string
}

func LoadKeys(paths KeyPaths) (*Keys, error) {
	accessPrivate, err := readPrivate(paths.AccessPrivatePath)
	if err != nil {
		return nil, fmt.Errorf("load access private key: %w", err)
	}
	accessPublic, err := readPublic(paths.AccessPublicPath)
	if err != nil {
		return nil, fmt.Errorf("load access public key: %w", err)
	}
	refreshPrivate, err := readPrivate(paths.RefreshPrivatePath)
	if err != nil {
		return nil, fmt.Errorf("load refresh private key: %w", err)
	}
	return &Keys{AccessPrivate: accessPrivate, AccessPublic: accessPublic, RefreshPrivate: refreshPrivate}, nil
}

func readPrivate(path string) (*rsa.PrivateKey, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return jwtlib.ParseRSAPrivateKeyFromPEM(raw)
}

func readPublic(path string) (*rsa.PublicKey, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return jwtlib.ParseRSAPublicKeyFromPEM(raw)
}
