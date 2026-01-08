package utils

import (
	"jwt/models"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Jwt struct{
	userId string
	jwt.RegisteredClaims
}
func GenerateToken(user *models.User) (string,error){
	claims:=Jwt{
		userId: user.Username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24*time.Hour)),
			IssuedAt: jwt.NewNumericDate(time.Now()),
		},

	}

	token:=jwt.NewWithClaims(jwt.SigningMethodHS256,claims)
	st,err:=token.SignedString([]byte("yadhu"))
	if err!=nil{
		return "",err
	}
	return st,nil
}