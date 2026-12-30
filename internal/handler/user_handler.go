package handler

import (
	"net/http"
	"shorturl/internal/model"
	"shorturl/internal/service"
	"strconv"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type UserHandler struct {
	logger *zap.Logger
}

func NewUserHandler(logger *zap.Logger) *UserHandler {
	return &UserHandler{logger: logger}
}

func (u *UserHandler) handleParamsUser(ctx *gin.Context) {
	name := ctx.Param("name")
	if name == "" {
		ctx.JSON(http.StatusOK, gin.H{"error": "名字参数不能为空"})
		return
	}
	age := ctx.Param("age")
	if age == "" {
		ctx.JSON(http.StatusOK, gin.H{"error": "年龄参数不能为空"})
		return
	}
	ageInt, err := strconv.Atoi(age)
	if err != nil {
		ctx.JSON(http.StatusOK, gin.H{"error": "年龄参数错误"})
		return
	}
	res := service.SayNameAge(name, ageInt)
	ctx.JSON(http.StatusOK, gin.H{"message": res})
}

func (u *UserHandler) handleQueryUser(ctx *gin.Context) {
	name := ctx.Query("name")
	if name == "" {
		ctx.JSON(http.StatusOK, gin.H{"error": "名字参数不能为空"})
		return
	}
	age := ctx.Query("age")
	if age == "" {
		ctx.JSON(http.StatusOK, gin.H{"error": "年龄参数不能为空"})
		return
	}
	ageInt, err := strconv.Atoi(age)
	if err != nil {
		ctx.JSON(http.StatusOK, gin.H{"error": "年龄参数错误"})
		return
	}
	res := service.SayNameAge(name, ageInt)
	ctx.JSON(http.StatusOK, gin.H{"message": res})
}

func (u *UserHandler) handleBodyUser(ctx *gin.Context) {

	var user model.User
	err := ctx.ShouldBindJSON(&user)
	if err != nil {
		ctx.JSON(http.StatusOK, gin.H{"error": "请求参数错误"})
		return
	}
	res := service.SayNameAge(user.Name, user.Age)
	ctx.JSON(http.StatusOK, gin.H{"message": res})
}

func (u *UserHandler) handleFormUser(ctx *gin.Context) {

	name := ctx.PostForm("name")
	age := ctx.PostForm("age")
	ageInt, err := strconv.Atoi(age)
	if err != nil {
		ctx.JSON(http.StatusOK, gin.H{"error": "年龄参数错误"})
		return
	}

	//var user model.User
	//err := ctx.ShouldBind(&user)
	//if err != nil {
	//	ctx.JSON(http.StatusOK, gin.H{"error": "请求参数错误"})
	//}
	res := service.SayNameAge(name, ageInt)
	ctx.JSON(http.StatusOK, gin.H{"message": res})
}
