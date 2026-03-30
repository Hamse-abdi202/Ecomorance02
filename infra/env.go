package infra

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

// "github.com/joho/godotenv"

type AppConfig struct {
	Port       string
	DBPassword string
	DBPort     string
	DBName     string
	DBHost     string
	DBUser     string
    jwtsecret string

}
var Configrations AppConfig

func Env() {
    if err := godotenv.Load(); err != nil {
        fmt.Println("failed to load .env")
    }
    Configrations.Port = os.Getenv("port")
    Configrations.DBHost = os.Getenv("DBHost")
    Configrations.DBUser = os.Getenv("DBUser")
    Configrations.DBPassword = os.Getenv("DBPassword")
    Configrations.DBName = os.Getenv("DBName")
    
    // Add these two lines:
    Configrations.DBPort = os.Getenv("DBPort") 
    Configrations.jwtsecret=os.Getenv("jwtsecret")
}
