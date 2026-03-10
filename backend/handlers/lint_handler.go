package handlers

import (
	"fmt"
	"net/http"

	"github.com/ThanadolU/simple-multi-language-linter/models"
	"github.com/ThanadolU/simple-multi-language-linter/services"
	"github.com/gin-gonic/gin"
)

func LintHandler(c *gin.Context) {
	var req models.LintRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request",
		})
		return
	}

	issues, err := services.AnalyzeCode(req.Language, req.Code)
	if err != nil {
		fmt.Println(err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	response := models.LintResponse{
		Issues: issues,
	}

	c.JSON(http.StatusOK, response)
}