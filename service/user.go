package service

import (
	// "os/user"

	// "github.com/Hamse/Ecomrence02/dtos"
	// "embed"

	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Hamse/Ecomrence02/constants"
	"github.com/Hamse/Ecomrence02/dtos"
	"github.com/Hamse/Ecomrence02/helpers"
	"github.com/Hamse/Ecomrence02/models"
	"github.com/Hamse/Ecomrence02/reposatory"
	
	"golang.org/x/crypto/bcrypt"
	// "golang.org/x/net/idna"
)

func CreateUser(user dtos.CreateUserDTO) (error){
// err:=reposatory.CreateUser(user)
// if err!=nil{
// 	return  err
// }
// return nil


Email:=strings.ToLower(user.Email)
if Existiguser:=reposatory.GetuserByemail(Email);
Existiguser!=nil{
	// shaqadani ma jogsan donto hadan return la dhigin
	// fmt.Println("err"+ error.Error())
	return errors.New("User with that Email already Existing! please use another Email")
}


	
newuser:=models.User{
Name: user.Name,
	Email: Email,
	Password: user.Password,
	Address: user.Address,
	// Created_at: data.users,

}

  hashbyte,err:=bcrypt.GenerateFromPassword([]byte(user.Password),10)
if err!=nil{
	fmt.Println("failed to hash password")
	return errors.New("Internal server error! please contact me support")
}
newuser.Password=string(hashbyte)
return  reposatory.CreateUser(newuser)
} 


func GetUsers() ([]models.User,error){
	return reposatory.GetUsers()
	// func hore uun return dheh madaamoo ay isku return type yihiin
}



func  Getoneuser(id int) (*models.User){
	return reposatory.Getoneuser(id)
} 



func Updateduser(id int, data dtos.Updateduserdto) error{
	return reposatory.Updateduser(id,data)
}


func LOginuser(pyloud dtos.Loginrequist) (*dtos.LoginuseResponse,error){
	Email:=strings.ToLower(pyloud.Email)
	Existiguser:=reposatory.GetuserByemail(Email)
	if Existiguser==nil{
		return nil,errors.New(constants.Deferrormsg)
	}
     err:=bcrypt.CompareHashAndPassword([]byte(Existiguser.Password),[]byte(pyloud.Password))
	 if err!=nil{
return nil,errors.New(constants.Deferrormsg)
	 }
	accesstokenexp:=time.Now().Add(15*time.Minute).Unix()
accesstoken,err:=helpers.Generatetoken(Email,"admin1213@@",accesstokenexp)
if err!=nil{
	return nil, errors.New("failed to generate Access toekn")
}

refreshtokenexp:=time.Now().Add(15*24*4).Unix()
refreshtoken,err:=helpers.Generatetoken(Email,"admin123@@" ,refreshtokenexp)
if err!=nil{
	return nil,errors.New("failed to generate Refresh token")
}


	
	

	return &dtos.LoginuseResponse{
		Accesstoken: *accesstoken, //maadmo pointer aha oo value laftiisa aynu u baahanahay ayu ka horeysinaya
		Refreshtoken:*refreshtoken, //is called refrenced 
		User:  *Existiguser,
	},nil
}

func Deletuser(id int) error{
	return  reposatory.Deletuser(id)
}
