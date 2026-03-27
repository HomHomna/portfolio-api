package handlers

import (
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// ดึง token จาก Header
		authHeader := c.GetHeader("Authorization")

		// เช็คว่ามี token ไหม
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "กรุณา Login ก่อน"})
			c.Abort()
			return
		}

		// ตัด "Bearer " ออก เหลือแค่ตัว token
		tokenString := strings.TrimPrefix(authHeader, "Bearer ")

		// ตรวจสอบ token
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			return []byte(os.Getenv("JWT_SECRET")), nil
		})

		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Token ไม่ถูกต้องหรือหมดอายุ"})
			c.Abort()
			return
		}

		// เก็บ user_id ไว้ใน context เผื่อใช้ทีหลัง
		claims := token.Claims.(jwt.MapClaims)
		c.Set("user_id", claims["user_id"])

		c.Next()
	}
}

// OptionalAuth — ไม่บังคับ token แต่ถ้ามีให้เช็คด้วย
func OptionalAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")

		if authHeader != "" && strings.HasPrefix(authHeader, "Bearer ") {
			tokenString := strings.TrimPrefix(authHeader, "Bearer ")

			token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
				return []byte(os.Getenv("JWT_SECRET")), nil
			})

			if err == nil && token.Valid {
				claims := token.Claims.(jwt.MapClaims)
				c.Set("user_id", claims["user_id"])
				c.Set("is_admin", true)
			}
		}

		c.Next()
	}
}
