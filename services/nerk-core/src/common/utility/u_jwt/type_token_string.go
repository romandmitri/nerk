package u_jwt

import (
	"github.com/golang-jwt/jwt"
	"nerk-core/src/common/config"
)

type TokenString string

func (ts TokenString) String() string {
	return string(ts)
}

func (ts TokenString) Parse(content Content) (TokenStruct, error) {
	claims := &Claims{jwt.StandardClaims{}, content}
	tokenStruct, err := jwt.ParseWithClaims(ts.String(), claims, func(token *jwt.Token) (interface{}, error) {
		return config.V.AuthenticationJwtSecret, nil
	})
	return TokenStruct{
		Token: tokenStruct,
	}, err
}
