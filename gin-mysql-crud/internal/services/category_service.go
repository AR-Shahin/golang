package services

import (
	"gin-mysql-crud/internal/models"
	"gin-mysql-crud/internal/repositories"
)

func GetCategories() ([]models.Category, error) {
	return repositories.GetAllCategories()
}

func GetCategory(id uint) (models.Category, error) {
	return repositories.GetCategoryByID(id)
}

func CreateCategory(category *models.Category) error {
	return repositories.CreateCategory(category)
}

func UpdateCategory(category *models.Category) error {
	return repositories.UpdateCategory(category)
}

func DeleteCategory(category *models.Category) error {
	return repositories.DeleteCategory(category)
}
