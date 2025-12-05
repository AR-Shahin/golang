package handlers

import (
	"gin-mysql-crud/pkg/response"

	"github.com/gin-gonic/gin"
)


func Index(c *gin.Context) {
	response.Success(c, "Welcome to the MySQL CRUD API")
}