package middleware

import (
	"net/http"
	"strings"

	"hajimi-go/internal/config"
	"hajimi-go/internal/models"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		var clientProvidedAPIKey string

		// 提取客户端提供的密钥
		// 1. 从 x-goog-api-key 头部获取
		if xGoogAPIKey := c.GetHeader("x-goog-api-key"); xGoogAPIKey != "" {
			clientProvidedAPIKey = xGoogAPIKey
		} else if key := c.Query("key"); key != "" {
			// 2. 从查询参数 key 获取
			clientProvidedAPIKey = key
		} else if authorization := c.GetHeader("Authorization"); authorization != "" {
			// 3. 从 Authorization 头部获取 (Bearer token)
			if strings.HasPrefix(authorization, "Bearer ") {
				clientProvidedAPIKey = strings.TrimPrefix(authorization, "Bearer ")
			}
		}

		// 验证密钥
		if clientProvidedAPIKey == "" || clientProvidedAPIKey != cfg.Password {
			c.JSON(http.StatusUnauthorized, models.ErrorResponse{
				Error: models.ErrorDetail{
					Message: "Unauthorized: Invalid token",
					Type:    "authentication_error",
				},
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

func WebAuthMiddleware(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		var password string

		// 从不同来源获取密码
		if pwd := c.GetHeader("X-Web-Password"); pwd != "" {
			password = pwd
		} else if pwd := c.PostForm("password"); pwd != "" {
			password = pwd
		} else {
			// 从JSON body获取
			var body struct {
				Password string `json:"password"`
			}
			if err := c.ShouldBindJSON(&body); err == nil {
				password = body.Password
			}
		}

		// 验证Web密码
		if password == "" || password != cfg.WebPassword {
			c.JSON(http.StatusUnauthorized, models.ErrorResponse{
				Error: models.ErrorDetail{
					Message: "Unauthorized: Invalid web password",
					Type:    "authentication_error",
				},
			})
			c.Abort()
			return
		}

		c.Next()
	}
}
