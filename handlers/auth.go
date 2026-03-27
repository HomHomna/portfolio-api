package handlers

import (
	"net/http"
	"os"
	"portfolio-api/db"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// @Summary      Login
// @Description  เข้าสู่ระบบด้วย email และ password
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body body LoginRequest true "Email และ Password"
// @Success      200  {object}  map[string]string
// @Failure      401  {object}  map[string]string
// @Router       /login [post]
func Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "กรุณากรอก email และ password"})
		return
	}

	// ดึง user จาก database
	var id int
	var hashedPassword string
	err := db.DB.QueryRow(
		"SELECT id, password FROM users WHERE email = $1",
		req.Email,
	).Scan(&id, &hashedPassword)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "email หรือ password ไม่ถูกต้อง"})
		return
	}

	// เช็ค password
	err = bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(req.Password))
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "email หรือ password ไม่ถูกต้อง"})
		return
	}

	// สร้าง access_token (หมดอายุ 15 นาที)
	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": id,
		"exp":     time.Now().Add(15 * time.Minute).Unix(),
	})
	accessTokenString, err := accessToken.SignedString([]byte(os.Getenv("JWT_SECRET")))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "เกิดข้อผิดพลาด"})
		return
	}

	// สร้าง refresh_token (หมดอายุ 7 วัน)
	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": id,
		"exp":     time.Now().Add(7 * 24 * time.Hour).Unix(),
	})
	refreshTokenString, err := refreshToken.SignedString([]byte(os.Getenv("JWT_SECRET")))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "เกิดข้อผิดพลาด"})
		return
	}

	// เก็บ refresh_token ลง database
	_, err = db.DB.Exec(`
		INSERT INTO refresh_tokens (user_id, token, expires_at)
		VALUES ($1, $2, $3)
	`, id, refreshTokenString, time.Now().Add(7*24*time.Hour))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "เกิดข้อผิดพลาด"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"access_token":  accessTokenString,
		"refresh_token": refreshTokenString,
	})
}

// @Summary      Refresh Token
// @Description  ขอ access_token ใหม่ด้วย refresh_token
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body body map[string]string true "Refresh Token"
// @Success      200  {object}  map[string]string
// @Failure      401  {object}  map[string]string
// @Router       /refresh [post]
func RefreshToken(c *gin.Context) {
	var body struct {
		RefreshToken string `json:"refresh_token" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "กรุณาส่ง refresh_token"})
		return
	}

	// เช็คว่า refresh_token มีอยู่ใน database และยังไม่หมดอายุ
	var userID int
	var expiresAt time.Time
	err := db.DB.QueryRow(`
		SELECT user_id, expires_at FROM refresh_tokens
		WHERE token = $1
	`, body.RefreshToken).Scan(&userID, &expiresAt)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "refresh_token ไม่ถูกต้อง"})
		return
	}

	// เช็คว่าหมดอายุหรือยัง
	if time.Now().After(expiresAt) {
		db.DB.Exec("DELETE FROM refresh_tokens WHERE token = $1", body.RefreshToken)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "refresh_token หมดอายุ กรุณา login ใหม่"})
		return
	}

	// ออก access_token ใหม่
	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": userID,
		"exp":     time.Now().Add(15 * time.Minute).Unix(),
	})
	accessTokenString, err := accessToken.SignedString([]byte(os.Getenv("JWT_SECRET")))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "เกิดข้อผิดพลาด"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"access_token": accessTokenString})
}

// @Summary      Logout
// @Description  ออกจากระบบและลบ refresh_token
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body body map[string]string true "Refresh Token"
// @Success      200  {object}  map[string]string
// @Router       /logout [post]
func Logout(c *gin.Context) {
	var body struct {
		RefreshToken string `json:"refresh_token" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "กรุณาส่ง refresh_token"})
		return
	}

	db.DB.Exec("DELETE FROM refresh_tokens WHERE token = $1", body.RefreshToken)
	c.JSON(http.StatusOK, gin.H{"message": "ออกจากระบบสำเร็จ"})
}
