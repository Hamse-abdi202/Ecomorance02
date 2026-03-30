package helpers

import (
	// "fmt"
	"time"

	// "github.com/Hamse/Ecomrence02/infra"
	"github.com/golang-jwt/jwt/v5"
)

// func waa generic wayo access io refresh token labadaba kaad donto wuu ku genaryd garaynayaasaa
func Generatetoken( sub , secret string, Exp int64) (*string, error) {
	// config:=infra.Configrations
	// var jwtsecret []byte
	


	claims := jwt.MapClaims{
		"sub":    sub,    //wixii lagu garan laa marka la generate gareyo tokenka e.g 
		// userka token kan lahi wa ayoo sida ID ,emial e.t.c
		"secret": secret, //secretkii tokenka lagu generate gayanyay
		"exp":    time.Now().Unix(),
		"nbf":    time.Now().Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenstr, err := token.SignedString([]byte(secret)) //tokenkii bu string u badalayaa
	if err!=nil{
		return nil,err
	}
	return  &tokenstr,nil

}