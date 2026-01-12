package utils

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type Jwt struct {
	UserID 	uint
	Email	string
	Role 	string
	jwt.RegisteredClaims
}

func GenerateAccessToken(u uint,r string) (string,error) {
	now:=time.Now()
	Claims:=Jwt{
		UserID:	u,
		Role: 	r,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:		"Yadhu-krishnan-api",
			Subject:	fmt.Sprint(u),
			Audience: 	jwt.ClaimStrings{"user-Service"},
			IssuedAt: 	jwt.NewNumericDate(now),
			ExpiresAt: 	jwt.NewNumericDate(now.Add(15*time.Minute)),
		},
	}

	Token:=jwt.NewWithClaims(jwt.SigningMethodHS256,Claims)
	Acctoken,err:=Token.SignedString([]byte("Yadhu-krishnan-p-AccessToken"))
	if err != nil {
		return "",err
	}
	return Acctoken,nil
}

func GenerateRefreshtoken(u uint,r string)(string,error){
	now:=time.Now()
	Claims:=Jwt{
		UserID: u,
		Role: 	r,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer: "Yadhu-krishnan-api",
			Subject: fmt.Sprint(u),
			Audience: jwt.ClaimStrings{"user-Service"},
			IssuedAt: jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(24*7*time.Hour)),
		},
	}
	Token:=jwt.NewWithClaims(jwt.SigningMethodHS256,Claims)
	refresh,err:=Token.SignedString([]byte("Yadhu-krishnan-p-RefreshToken"))

	if err !=nil{
		return "",err
	}
	return refresh,nil
}


func ValidateAccessToken(s string)(*Jwt,error){
	Claims:=&Jwt{}

	t,err:=jwt.ParseWithClaims(
		s,
		Claims,
		func(t *jwt.Token)(any,error){ 
			if _,ok:=t.Method.(*jwt.SigningMethodHMAC);!ok{
				return nil,jwt.ErrInvalidKeyType
			} 
			return []byte("Yadhu-krishnan-p-AccessToken"),nil
		},
		jwt.WithAudience("user-Service"),
		jwt.WithIssuer("Yadhu-krishnan-api"),
	)

	if err != nil{
		return nil,err
	}
	if !t.Valid {
		return nil,jwt.ErrTokenInvalidClaims
	}

	return Claims,nil
}

func ValidateRefreshToken(s string)(*Jwt,error){
	Claims:=&Jwt{}

	token,err:=jwt.ParseWithClaims(
		s,
		Claims,
		func(t *jwt.Token)(any,error){
			if _,ok:=t.Method.(*jwt.SigningMethodHMAC);!ok{
				return nil,jwt.ErrTokenInvalidClaims
			}
			return []byte("Yadhu-krishnan-p-RefreshToken"),nil
		},
	)
	if err !=nil{
		return nil,err
	}
	if !token.Valid{
		return nil,jwt.ErrTokenExpired
	}
	return Claims,nil
}

func Hash(s string)(string){
	H,_:=bcrypt.GenerateFromPassword([]byte(s),bcrypt.DefaultCost)
	return string(H)
}

func CheckHash(h string,p string)(error){
	return bcrypt.CompareHashAndPassword([]byte(h),[]byte(p))
}