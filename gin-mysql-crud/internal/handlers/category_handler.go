package handlers

import (
	"gin-mysql-crud/internal/models"
	"gin-mysql-crud/internal/services"
	"gin-mysql-crud/pkg/response"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func GetCategories(c *gin.Context) {
	categories, err := services.GetCategories()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(c, categories)
}

func GetCategory(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	category, err := services.GetCategory(uint(id))
	if err != nil {
		response.Error(c, http.StatusNotFound, "Category not found")
		return
	}
	response.Success(c, category)
}

func CreateCategory(c *gin.Context) {
	var category models.Category
	if err := c.ShouldBindJSON(&category); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	if err := services.CreateCategory(&category); err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, category)
}

func UpdateCategory(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	category, err := services.GetCategory(uint(id))
	if err != nil {
		response.Error(c, http.StatusNotFound, "Category not found")
		return
	}

	if err := c.ShouldBindJSON(&category); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	if err := services.UpdateCategory(&category); err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, category)
}

func DeleteCategory(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	category, err := services.GetCategory(uint(id))
	if err != nil {
		response.Error(c, http.StatusNotFound, "Category not found")
		return
	}

	if err := services.DeleteCategory(&category); err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Message(c, "Category deleted successfully")
}
