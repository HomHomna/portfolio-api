package handlers

import (
	"database/sql"
	"net/http"
	"portfolio-api/db"

	"github.com/gin-gonic/gin"
)

type ProjectRequest struct {
	Title       string `json:"title" binding:"required"`
	Description string `json:"description"`
	ImageURL    string `json:"image_url"`
	SiteURL     string `json:"site_url"`
	IsPublished bool   `json:"is_published"`
}

// @Summary      ดึงผลงานทั้งหมด
// @Description  ถ้าไม่มี token จะเห็นแค่ที่ publish แล้ว
// @Tags         projects
// @Produce      json
// @Param        search  query  string  false  "ค้นหาจากชื่อผลงาน"
// @Success      200  {array}   map[string]interface{}
// @Router       /projects [get]
func GetProjects(c *gin.Context) {
	isAdmin, _ := c.Get("is_admin")
	search := c.Query("search") // รับค่า search จาก query string

	var rows *sql.Rows
	var err error

	if isAdmin == true {
		if search != "" {
			rows, err = db.DB.Query(`
				SELECT id, title, description, image_url, site_url, is_published, created_at
				FROM projects
				WHERE title ILIKE $1
				ORDER BY created_at DESC
			`, "%"+search+"%")
		} else {
			rows, err = db.DB.Query(`
				SELECT id, title, description, image_url, site_url, is_published, created_at
				FROM projects
				ORDER BY created_at DESC
			`)
		}
	} else {
		if search != "" {
			rows, err = db.DB.Query(`
				SELECT id, title, description, image_url, site_url, is_published, created_at
				FROM projects
				WHERE is_published = true AND title ILIKE $1
				ORDER BY created_at DESC
			`, "%"+search+"%")
		} else {
			rows, err = db.DB.Query(`
				SELECT id, title, description, image_url, site_url, is_published, created_at
				FROM projects
				WHERE is_published = true
				ORDER BY created_at DESC
			`)
		}
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "ดึงข้อมูลไม่ได้"})
		return
	}
	defer rows.Close()

	var projects []gin.H
	for rows.Next() {
		var id int
		var title, description, imageURL, siteURL string
		var isPublished bool
		var createdAt string

		rows.Scan(&id, &title, &description, &imageURL, &siteURL, &isPublished, &createdAt)

		projects = append(projects, gin.H{
			"id":           id,
			"title":        title,
			"description":  description,
			"image_url":    imageURL,
			"site_url":     siteURL,
			"is_published": isPublished,
			"created_at":   createdAt,
		})
	}

	if projects == nil {
		projects = []gin.H{}
	}

	c.JSON(http.StatusOK, projects)
}

// @Summary      ดึงผลงานชิ้นเดียว
// @Tags         projects
// @Produce      json
// @Param        id   path      int  true  "Project ID"
// @Success      200  {object}  map[string]interface{}
// @Failure      404  {object}  map[string]string
// @Router       /projects/{id} [get]
func GetProject(c *gin.Context) {
	id := c.Param("id")
	isAdmin, _ := c.Get("is_admin")

	var projectID int
	var title, description, imageURL, siteURL string
	var isPublished bool
	var createdAt string

	err := db.DB.QueryRow(`
		SELECT id, title, description, image_url, site_url, is_published, created_at
		FROM projects WHERE id = $1
	`, id).Scan(&projectID, &title, &description, &imageURL, &siteURL, &isPublished, &createdAt)

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "ไม่พบ Project นี้"})
		return
	}

	if isAdmin != true && !isPublished {
		c.JSON(http.StatusNotFound, gin.H{"error": "ไม่พบ Project นี้"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id":           projectID,
		"title":        title,
		"description":  description,
		"image_url":    imageURL,
		"site_url":     siteURL,
		"is_published": isPublished,
		"created_at":   createdAt,
	})
}

// @Summary      สร้างผลงานใหม่
// @Tags         projects
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body body ProjectRequest true "ข้อมูลผลงาน"
// @Success      201  {object}  map[string]interface{}
// @Failure      401  {object}  map[string]string
// @Router       /projects [post]
func CreateProject(c *gin.Context) {
	var req ProjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "กรุณากรอก title"})
		return
	}

	var id int
	err := db.DB.QueryRow(`
		INSERT INTO projects (title, description, image_url, site_url, is_published)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id
	`, req.Title, req.Description, req.ImageURL, req.SiteURL, req.IsPublished).Scan(&id)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "สร้าง Project ไม่ได้"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"id":      id,
		"message": "สร้าง Project สำเร็จ",
	})
}

// @Summary      แก้ไขผลงาน
// @Tags         projects
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      int  true  "Project ID"
// @Param        body body ProjectRequest true "ข้อมูลผลงาน"
// @Success      200  {object}  map[string]string
// @Failure      401  {object}  map[string]string
// @Router       /projects/{id} [put]
func UpdateProject(c *gin.Context) {
	id := c.Param("id")

	var req ProjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ข้อมูลไม่ถูกต้อง"})
		return
	}

	result, err := db.DB.Exec(`
		UPDATE projects
		SET title=$1, description=$2, image_url=$3, site_url=$4, is_published=$5, updated_at=NOW()
		WHERE id=$6
	`, req.Title, req.Description, req.ImageURL, req.SiteURL, req.IsPublished, id)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "แก้ไข Project ไม่ได้"})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "ไม่พบ Project นี้"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "แก้ไข Project สำเร็จ"})
}

// @Summary      ลบผลงาน
// @Tags         projects
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      int  true  "Project ID"
// @Success      200  {object}  map[string]string
// @Failure      401  {object}  map[string]string
// @Router       /projects/{id} [delete]
func DeleteProject(c *gin.Context) {
	id := c.Param("id")

	result, err := db.DB.Exec("DELETE FROM projects WHERE id = $1", id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "ลบ Project ไม่ได้"})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "ไม่พบ Project นี้"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "ลบ Project สำเร็จ"})
}
