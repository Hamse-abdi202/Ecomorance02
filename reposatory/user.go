package reposatory

import (
	// "errors"

	"errors"
	"fmt"
	"time"

	"github.com/Hamse/Ecomrence02/dtos"
	"github.com/Hamse/Ecomrence02/infra"
	"github.com/Hamse/Ecomrence02/models"
)

// wa ina DB galisaa
	
func CreateUser(user models.User) error{
	// if err:=infra.DB.Create(&user).Error;err!=nil{
	// 	return err
	// }
// 	return  nil
// // err:=infra.DB.Create(&user).Error
// // if err!=nil{
// // 	return err
// // }
// return  nil

return infra.DB.Create(&user).Error
// intani insert gii sql ayay u dhigantaa  markaa table data 


 }


 func GetUsers() ([]models.User ,error ){
	var users []models.User
	//multiple value
	err:=infra.DB.Find(&users).Error
	if err!=nil{
		return nil,err
	}
	return users,nil
 }


 func Getoneuser(id int) *models.User{
	var user models.User
	if err:=infra.DB.Where("id=?",id) .First(&user).Error ; err!=nil{
		return nil
	}
	return &user

 } 



 func Updateduser(id int, data dtos.Updateduserdto) error{
	user:=Getoneuser(id)
	if user==nil{
		return errors.New("user doesn't exit")
	}
	// hadey data ku jirto
Updateduser:=models.User{
	ID:uint(id),
	Name: data.Name,
	Address: data.Address,
	Password: data.Password,
	Email: user.Email,
	Created_at: user.Created_at,
	Updated_at: time.Now(),
}
// value haduu jirey way update garaysaa hadanu hore u jirina way usamaynaysa
	err:=infra.DB.Save(&Updateduser).Error;
	if err!=nil{
		fmt.Println("err"+err.Error())
		return  errors.New("failed to update user")
	}
	// hadi waxkastaaba si saxa u dhacaan
	return nil
 }

 func GetuserByemail(email string) *models.User{
	var user models.User

	err:=infra.DB.Where("email=?",email).First(&user).Error
	if err!=nil{
		return  nil
	}
	return &user
 }




 func Deletuser(id int)  error{
	user:=Getoneuser(id)
	if user!=nil{
	fmt.Println("user doesn't exist")
	}
	err:=infra.DB.Delete(&models.User{},id)
	if err!=nil{
		// fmt.Println("err: " + error )
		return  errors.New("failed to delet user")

	}
	return  nil
 }