package handler

import (
	"net/http"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type FileHandler struct {
	logger *zap.Logger
}

func NewFileHandler(logger *zap.Logger) *FileHandler {
	return &FileHandler{logger: logger}

}

func (f *FileHandler) handleDownload(ctx *gin.Context) {
	userFile := ctx.Query("userFile")
	ctx.File(filepath.Join("uploads", userFile))
	//ctx.FileAttachment(filepath.Join("uploads", userFile), "download.pdf")
}

func (f *FileHandler) handleFileUpload(ctx *gin.Context) {
	user := ctx.PostForm("user")
	if user == "" {
		ctx.JSON(http.StatusOK, gin.H{"error": "用户参数不能为空"})
		return
	}

	file, err := ctx.FormFile("file")
	if err != nil {
		ctx.JSON(http.StatusOK, gin.H{"error": "文件参数错误"})
		return
	}

	err = ctx.SaveUploadedFile(file, filepath.Join("uploads", user, file.Filename))
	if err != nil {
		ctx.JSON(http.StatusOK, gin.H{"error": "文件保存错误"})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "文件上传成功"})
}
