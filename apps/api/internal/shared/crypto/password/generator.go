package password

import (
	"crypto/rand"
	"errors"
	"math/big"
)

const generatedPasswordLength = 20

const generatedPasswordAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz23456789!@#$%"

var ErrGeneratePassword = errors.New("could not generate password")

func Generate() (string, error) {
	result := make([]byte, generatedPasswordLength)
	limit := big.NewInt(int64(len(generatedPasswordAlphabet)))
	for index := range result {
		value, err := rand.Int(rand.Reader, limit)
		if err != nil {
			return "", ErrGeneratePassword
		}
		result[index] = generatedPasswordAlphabet[value.Int64()]
	}
	return string(result), nil
}
