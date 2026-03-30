package main

import (
	"log/slog"

	"github.com/Hamse/Ecomrence02/infra"
	"github.com/Hamse/Ecomrence02/routes"
	"github.com/gin-gonic/gin"
)

func main() {
	infra.Env()
	Config:=infra.Configrations
	infra.ConnectedDB()
r:=gin.Default()
routes.RegisterRoutes(r)

slog.Info("application is running ","port", Config.Port)
r.Run(Config.Port)
}