package routes

import (
	"github.com/Hamse/Ecomrence02/handler"
	middlerwares "github.com/Hamse/Ecomrence02/middlewares"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(c *gin.Engine){
	usergroup:=c.Group("/users")
	{
		usergroup.POST("/create",middlerwares.Testingmiddleware(), handler.CreateUser)
		usergroup.GET("/List",middlerwares.Testingmiddleware(), handler.GetUsers)
		// usergroup.GET("/List",handler.GetUsers)
		usergroup.GET("/:id",handler.Getoneuser)
		// : calaamadaasi waxay shegaysaa in value ga halkaan gali donaa isbadbadlidoono
		
		usergroup.POST("/login",handler.LOginuser )
		usergroup.DELETE("/delete/:id", handler.DeleteUser)
	}
}