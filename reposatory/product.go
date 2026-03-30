package reposatory

import (
	"github.com/Hamse/Ecomrence02/infra"
	"github.com/Hamse/Ecomrence02/models"
)

func Createproduct(product models.Product) error {
	return infra.DB.Create(&product).Error
}


func Getproducts() ([]models.Product,error){
	var products []models.Product
	err:=infra.DB.Find(products).Error
	if err!=nil{
		return nil,err
	}
	return products,nil
}


func Getoneproduct(id int) *models.Product{
	var product models.Product

if err:=infra.DB.First(product).Error;err!=nil{
	return nil
}
return &product

}


