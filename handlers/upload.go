package handlers

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"portfolio-api/db"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/minio/minio-go/v7"
)

// @Summary      อัพโหลดรูปภาพ
// @Tags         projects
// @Accept       multipart/form-data
// @Produce      json
// @Security     BearerAuth
// @Param        id     path      int   true  "Project ID"
// @Param        image  formData  file  true  "รูปภาพ"
// @Success      200    {object}  map[string]string
// @Failure      401    {object}  map[string]string
// @Router       /projects/{id}/image [post]

func UploadImage(c *gin.Context) {
	id := c.Param("id")

	// รับไฟล์จาก request
	file, header, err := c.Request.FormFile("image")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "กรุณาแนบไฟล์รูปภาพ"})
		return
	}
	defer file.Close()

	// เช็ค extension ว่าเป็นรูปภาพจริงไหม
	ext := filepath.Ext(header.Filename)
	allowedExts := map[string]bool{
		".jpg":  true,
		".jpeg": true,
		".png":  true,
		".webp": true,
	}
	if !allowedExts[ext] {
		c.JSON(http.StatusBadRequest, gin.H{"error": "รองรับเฉพาะไฟล์ .jpg, .jpeg, .png, .webp"})
		return
	}

	// สร้างชื่อไฟล์ใหม่ไม่ให้ซ้ำกัน
	filename := fmt.Sprintf("projects/%s_%d%s", id, time.Now().Unix(), ext)

	// อัพโหลดไป MinIO
	bucket := os.Getenv("MINIO_BUCKET")
	_, err = db.MinIO.PutObject(
		context.Background(),
		bucket,
		filename,
		file,
		header.Size,
		minio.PutObjectOptions{
			ContentType: header.Header.Get("Content-Type"),
		},
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "อัพโหลดรูปไม่ได้"})
		return
	}

	// สร้าง URL ของรูป
	imageURL := fmt.Sprintf("http://%s/%s/%s",
		os.Getenv("MINIO_ENDPOINT"),
		bucket,
		filename,
	)

	// อัพเดท image_url ใน database
	_, err = db.DB.Exec(
		"UPDATE projects SET image_url = $1, updated_at = NOW() WHERE id = $2",
		imageURL, id,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "บันทึก URL รูปไม่ได้"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":   "อัพโหลดรูปสำเร็จ",
		"image_url": imageURL,
	})
}
