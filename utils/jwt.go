package utils

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type Jwt struct {
	UserID string `json:"userId"`
	jwt.RegisteredClaims
}

func GenerateToken(user string) (string, error) {
	claims := Jwt{
		UserID: user,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(15 * time.Minute)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	st, err := token.SignedString([]byte("Yadhu"))
	if err != nil {
		return "", err
	}
	return st, nil
}

func GenerateRefreshtoken(user string) (string, error) {
	claims := Jwt{
		UserID: user,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(7 * 24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	ss, err := token.SignedString([]byte("Yadhu"))
	if err != nil {
		return "", err
	}
	return ss, nil

}

func ValidateToken(token string) (*Jwt, error) {
	stoken, err := jwt.ParseWithClaims(token, &Jwt{}, func(token *jwt.Token) (any, error) {
		return []byte("Yadhu"), nil
	})
	if err != nil {
		return nil, err
	}
	claims, ok := stoken.Claims.(*Jwt)
	if !ok || !stoken.Valid {
		return nil, jwt.ErrTokenInvalidClaims
	}
	return claims, nil
}

func ValidateRefreshtoken(token string) (*Jwt, error) {
	tokens, err := jwt.ParseWithClaims(token, &Jwt{}, func(token *jwt.Token) (any, error) {
		return []byte("Yadhu"), nil
	})
	if err != nil {
		return nil, err
	}
	claims, ok := tokens.Claims.(*Jwt)
	if !tokens.Valid || !ok {
		return nil, jwt.ErrTokenInvalidClaims
	}
	return claims, nil

}

func Refresh(c *gin.Context) {
	token, err := c.Cookie("refresh")

	if err != nil {
		c.JSON(400, gin.H{"err": "missing refresh token"})
		return
	}

	claims, erre := ValidateRefreshtoken(token)
	if erre != nil {
		c.JSON(400, gin.H{"err": "invalid refresh token"})
		return
	}
	newtok, err := GenerateToken(claims.UserID)
	if err != nil {
		c.JSON(500, gin.H{"err": "could not generate token"})
		return
	}
	c.SetCookie("Auth", newtok, 15*60, "/", "localhost", false, true)
	c.JSON(200, gin.H{"access_token": newtok})

}
