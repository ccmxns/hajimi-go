package api

import (
	"net/http"

	"hajimi-go/internal/api/handlers"
	"hajimi-go/internal/api/middleware"
	"hajimi-go/internal/config"
	"hajimi-go/internal/services/gemini"
	"hajimi-go/internal/utils/apikey"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine, cfg *config.Config) {
	// 创建服务实例
	geminiClient := gemini.NewClient()
	keyManager := apikey.NewManager(cfg.GeminiAPIKeys, cfg.InvalidAPIKeys)

	// 创建处理器
	chatHandler := handlers.NewChatHandler(cfg, geminiClient, keyManager)
	modelsHandler := handlers.NewModelsHandler(cfg, geminiClient, keyManager)

	// 全局中间件
	r.Use(gin.Logger())
	r.Use(gin.Recovery())

	// CORS中间件
	if len(cfg.AllowedOrigins) > 0 {
		r.Use(middleware.CORSMiddleware(cfg.AllowedOrigins))
	}

	// 健康检查端点（不需要认证）
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":    "ok",
			"timestamp": gin.H{},
		})
	})

	// API路由组
	api := r.Group("/v1")
	{
		// 应用认证和限流中间件
		api.Use(middleware.AuthMiddleware(cfg))
		api.Use(middleware.RateLimitMiddleware(cfg))

		// 模型列表端点
		api.GET("/models", modelsHandler.ListModels)

		// 聊天完成端点
		api.POST("/chat/completions", chatHandler.ChatCompletions)
	}

	// 兼容性路由（不带/v1前缀）
	compat := r.Group("")
	{
		compat.Use(middleware.AuthMiddleware(cfg))
		compat.Use(middleware.RateLimitMiddleware(cfg))

		compat.GET("/models", modelsHandler.ListModels)
		compat.POST("/chat/completions", chatHandler.ChatCompletions)
	}

	// 仪表板路由组（需要Web认证）
	dashboard := r.Group("/api")
	{
		dashboard.Use(middleware.WebAuthMiddleware(cfg))

		// TODO: 添加仪表板API端点
		dashboard.GET("/stats", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"active_requests": 0,
				"cache_entries":   0,
				"api_keys_count":  keyManager.GetKeyCount(),
			})
		})
	}

	// 静态文件服务（如果有前端）
	dashboardPath := "/"
	if cfg.DashboardURL != "" {
		dashboardPath = "/" + cfg.DashboardURL
	}

	r.GET(dashboardPath, func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", gin.H{
			"api_url": "http://" + c.Request.Host + "/v1",
		})
	})

	// 启动时初始化模型列表
	go func() {
		if apiKey := keyManager.GetAvailableKey(); apiKey != "" {
			if models, err := geminiClient.ListAvailableModels(r.BaseContext(), apiKey); err == nil {
				geminiClient.SetAvailableModels(models)
			}
		}
	}()
}
