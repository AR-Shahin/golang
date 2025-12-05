package repositories

import (
	"gin-mysql-crud/config"
	"gin-mysql-crud/internal/models"
)

func GetAllCategories() ([]models.Category, error) {
	var categories []models.Category
	result := config.DB.Preload("Products").Find(&categories)
	return categories, result.Error
}

func GetCategoryByID(id uint) (models.Category, error) {
	var category models.Category
	result := config.DB.Preload("Products").First(&category, id)
	return category, result.Error
}

func CreateCategory(category *models.Category) error {
	return config.DB.Create(category).Error
}

func UpdateCategory(category *models.Category) error {
	return config.DB.Save(category).Error
}

func DeleteCategory(category *models.Category) error {
	return config.DB.Delete(category).Error
}
