package handlers

import (
	"gin-mysql-crud/internal/models"
	"gin-mysql-crud/internal/services"
	"gin-mysql-crud/pkg/response"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func GetProducts(c *gin.Context) {
	products, err := services.GetProducts()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(c, products)
}

func GetProduct(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	product, err := services.GetProduct(uint(id))
	if err != nil {
		response.Error(c, http.StatusNotFound, "Product not found")
		return
	}
	response.Success(c, product)
}

func CreateProduct(c *gin.Context) {
	var product models.Product
	if err := c.ShouldBindJSON(&product); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	if err := services.CreateProduct(&product); err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, product)
}

func UpdateProduct(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	product, err := services.GetProduct(uint(id))
	if err != nil {
		response.Error(c, http.StatusNotFound, "product not found")
		return
	}

	if err := c.ShouldBindJSON(&product); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	if err := services.UpdateProduct(&product); err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, product)
}

func DeleteProduct(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	product, err := services.GetProduct(uint(id))
	if err != nil {
		response.Error(c, http.StatusNotFound, "product not found")
		return
	}

	if err := services.DeleteProduct(&product); err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Message(c, "product deleted successfully")
}
