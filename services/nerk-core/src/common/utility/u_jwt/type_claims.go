package u_jwt

import "github.com/golang-jwt/jwt"

// Claims implements jwt.Claims
type Claims struct {
	jwt.StandardClaims
	Content Content `json:"content"`
}
