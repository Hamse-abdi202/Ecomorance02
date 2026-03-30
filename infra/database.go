package infra

import (
	"fmt"

	// "github.com/Hamse/Ecomrence02/infra"
	"github.com/Hamse/Ecomrence02/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)
var DB *gorm.DB
func ConnectedDB() {
	config:=Configrations
	// dsn:="host=localhost user=postgres password=123456 port=5432 dbname=ecomrance02 sslmode=disable"
dsn := fmt.Sprintf(
    "host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
    config.DBHost,
    config.DBUser,
    config.DBPassword,
    config.DBName,
	config.DBPort,
)


// dsn:=fmt.Sprintf("host=%s",config.DBHost)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("Failed to connect to database: " + err.Error())
	}
	

	db.AutoMigrate(&models.User{},models.Product{} )
	// empthy user
	

	DB = db
}
