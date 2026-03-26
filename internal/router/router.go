package router

import (
	"github.com/CodeEnthusiast09/string-analyzer/internal/handlers"
	"github.com/gin-gonic/gin"
)

func SetupRouter(sh *handlers.StringHandler) *gin.Engine {
	r := gin.Default()

	r.POST("/strings", sh.CreateString)

	r.GET("/strings", sh.GetAllStrings)

	r.GET("/strings/filter-by-natural-language", sh.GetStringsByNaturalLanguage)

	r.GET("/strings/:value", sh.GetString)

	r.DELETE("/strings/:value", sh.DeleteString)

	return r
}
