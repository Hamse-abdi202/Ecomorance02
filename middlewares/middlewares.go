package middlerwares

import (
	// "go/token"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)
var  Jwtsecret="admin123@@"
func Testingmiddleware() gin.HandlerFunc{
	return  func(c*gin.Context){

	AuthHeader:=c.GetHeader("authorization")
	if AuthHeader==""{
		
		c.JSON(http.StatusUnauthorized,gin.H{
			"message":"Missing Authentication Header",
		})
		c.Abort()
		return 
	}
	tokenstr:=AuthHeader[7:]
	Bearer:=AuthHeader[:6]
if Bearer !="Bearer"{
	c.JSON(http.StatusUnauthorized,gin.H{
		"message":"Invalid Authorization header",
	})
}
jwt.Parse(tokenstr, func(token *jwt.Token) (interface{} , error){
return  Jwtsecret,nil
})


}
}