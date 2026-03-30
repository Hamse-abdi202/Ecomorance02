package dtos

import "github.com/Hamse/Ecomrence02/models"

type CreateUserDTO struct {
	Name     string `json:"name" binding:"required,max=30"`
	Password string `json:"password" binding:"required,min=8,max=128"`
	Email    string `json:"email" binding:"required,email"`
	Address  string `json:"Address"`
}

type Updateduserdto struct {
	Name     string `json:"name" binding:"required,max=30"`
	Password string `json:"password" binding:"required,min=8,max=128"`
	Address  string `json:"Address"`
}

type Loginrequist struct {
	Email    string `json:"Email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8,max=128"`
}

type LoginuseResponse struct {
	Accesstoken  string `json:"access_token"`
	Refreshtoken string `json:"Refresh_token"`
	User         models.User `json:"user"`
}


