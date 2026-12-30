package handler

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(engine *gin.Engine,
	userHandler *UserHandler,
	fileHandler *FileHandler) {

	engine.GET("/ping", func(context *gin.Context) {
		context.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})
	engine.Use(func(context *gin.Context) {
		fmt.Println("global middleware")
	})

	userGroup := engine.Group("/user")
	userGroup.Use(func(context *gin.Context) {
		fmt.Println("userGroup middleware")
	})
	{
		userGroup.GET("/:name/:age", userHandler.handleParamsUser)
		userGroup.GET("", userHandler.handleQueryUser)
		userGroup.POST("/body", userHandler.handleBodyUser)
		userGroup.POST("/form", userHandler.handleFormUser)
	}

	fileGroup := engine.Group("/file")
	fileGroup.Use(func(context *gin.Context) {
		fmt.Println("fileGroup middleware")
	})
	{
		fileGroup.POST("/upload", fileHandler.handleFileUpload)
		fileGroup.GET("/download", fileHandler.handleDownload)
	}
}
