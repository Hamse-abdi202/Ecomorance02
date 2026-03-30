package handler

import (
	"net/http"
	"strconv"

	// "strconv"

	"github.com/Hamse/Ecomrence02/dtos"
	"github.com/Hamse/Ecomrence02/service"
	"github.com/gin-gonic/gin"
	// "github.com/go-playground/validator/v10/translations/id"
)

func CreateUser(c *gin.Context) {
	var body dtos.CreateUserDTO

	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid info",
			"err":     err.Error(),
		})
		return
	}

	err := service.CreateUser(body)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "something went wrong! please contact support",
			"err":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "successfully created",
	})
}

func GetUsers(c *gin.Context) {
	users, err := service.GetUsers()
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "not found",
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"users":   users,
	})
}

func Getoneuser(c *gin.Context) {
	idstr := c.Param("id")
	id, err := strconv.Atoi(idstr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"err":     err.Error(),
			"message": "invalid user id",
		})
		return
	}
	user := service.Getoneuser(id)
	c.JSON(http.StatusNotFound, gin.H{
		"message": "user not found",
		// "err":err.Error(),
	})

	c.JSON(http.StatusOK, gin.H{
		"message": "user found successfly",
		"user":    user,
	})

}

func UpdateduserHandler(c *gin.Context) {
	idstr := c.Param("id")
	id, err := strconv.Atoi(idstr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid data",
			"err":     err.Error(),
		})
		return
	}
	var body dtos.Updateduserdto
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"message": "user not found",
			"err":     err.Error(),
		})
		return
	}
	err = service.Updateduser(id, body)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"message": "failed to update user",
			"err":     err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "user updated successfuly",
	})

}

func LOginuser(c *gin.Context) {
	var LOginreq dtos.Loginrequist
	if err := c.ShouldBindJSON(&LOginreq); err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"message": "user not found",
			// "err":err.Error(),
		})
		return
	}
	loginRespon, err := service.LOginuser(LOginreq)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "user found successfly",
		"user":    loginRespon,
	})

}
func DeleteUser(c *gin.Context) {
    idStr := c.Param("id")
    id, err := strconv.Atoi(idStr)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "message": "invalid id",
            "err":     err.Error(),
        })
        return
    }

    err = service.Deletuser(id)
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{
            "message": "failed to delete user",
            "err":     err.Error(),
        })
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "message": "user deleted successfully",
    })
}