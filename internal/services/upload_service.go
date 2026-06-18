package services

import (
	"fmt"
	"mime/multipart"
	"path/filepath"
	"time"

	"github.com/gin-gonic/gin"
)

type UploadService struct{}

func NewUploadService() *UploadService { return &UploadService{} }
func (s *UploadService) SaveArticleThumbnail(c *gin.Context, file *multipart.FileHeader) (string, error) {
	name := fmt.Sprintf("%d%s", time.Now().UnixNano(), filepath.Ext(file.Filename))
	path := filepath.Join("uploads/articles", name)
	return "/" + path, c.SaveUploadedFile(file, path)
}
