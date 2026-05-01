package auth

import (
	"fmt"

	"github.com/canfire/goar/config"
)

var jwtSecrets = map[string][]byte{}

func RegisterJwtSecret(issuer string, secret string) {
	jwtSecrets[issuer] = []byte(secret)
}

func GetJwtSecret(issuer string) ([]byte, error) {
	if secret, ok := jwtSecrets[issuer]; ok {
		return secret, nil
	}
	jwtConf := config.Conf().MainConf.JWT
	if jwtConf.Secret != "" {
		return []byte(jwtConf.Secret), nil
	}
	return []byte(""), fmt.Errorf("jwt secret for issuer %s not found", issuer)
}