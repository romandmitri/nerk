package u_jwt

import (
	"github.com/golang-jwt/jwt"
	"math"
	"nerk-core/src/common/config"
	"nerk-core/src/common/utility/u_error"
	"time"
)

type TokenStruct struct {
	Token *jwt.Token
}

func TokenStructNew(content Content) TokenStruct {
	return TokenStruct{
		Token: jwt.NewWithClaims(jwt.SigningMethodHS256, &Claims{
			jwt.StandardClaims{},
			content,
		}),
	}
}

func (ts *TokenStruct) SetExpiresAt(timeExpire time.Time) {
	if claims, ok := ts.Token.Claims.(*Claims); ok {
		claims.ExpiresAt = timeExpire.Unix()
	}
}

func (ts *TokenStruct) SignAtDefault() TokenString {
	t := time.Now().Add(time.Duration(config.V.AuthenticationJwtDuration) * time.Minute)
	return ts.SignAt(t)
}

func (ts TokenStruct) SignAtMax() TokenString {
	t := time.Now().Add(math.MaxInt64)
	return ts.SignAt(t)
}

func (ts *TokenStruct) SignAt(timeExpire time.Time) TokenString {
	ts.SetExpiresAt(timeExpire)
	tokenString, err := ts.Token.SignedString(config.V.AuthenticationJwtSecret)
	u_error.Handle(err)
	return TokenString(tokenString)
}
