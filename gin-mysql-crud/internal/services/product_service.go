package services

import (
	"gin-mysql-crud/internal/models"
	"gin-mysql-crud/internal/repositories"
)

func GetProducts() ([]models.Product, error) {
	return repositories.GetAllProducts()
}

func GetProduct(id uint) (models.Product, error) {
	return repositories.GetProductByID(id)
}

func CreateProduct(product *models.Product) error {
	return repositories.CreateProduct(product)
}

func UpdateProduct(product *models.Product) error {
	return repositories.UpdateProduct(product)
}

func DeleteProduct(product *models.Product) error {
	return repositories.DeleteProduct(product)
}
