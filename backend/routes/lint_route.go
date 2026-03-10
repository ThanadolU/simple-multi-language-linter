package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/ThanadolU/simple-multi-language-linter/handlers"
)

func LintRoute(r *gin.RouterGroup) {
	lintGroup := r.Group("/lint")

	lintGroup.POST("", handlers.LintHandler)
}