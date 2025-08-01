package handlers

import (
	"context"
	"net/http"
	"time"

	"hajimi-go/internal/config"
	"hajimi-go/internal/models"
	"hajimi-go/internal/services/gemini"
	"hajimi-go/internal/utils/apikey"
	"hajimi-go/internal/utils/logger"

	"github.com/gin-gonic/gin"
)

type ModelsHandler struct {
	config       *config.Config
	geminiClient *gemini.Client
	keyManager   *apikey.Manager
}

func NewModelsHandler(cfg *config.Config, geminiClient *gemini.Client, keyManager *apikey.Manager) *ModelsHandler {
	return &ModelsHandler{
		config:       cfg,
		geminiClient: geminiClient,
		keyManager:   keyManager,
	}
}

func (h *ModelsHandler) ListModels(c *gin.Context) {
	// 尝试从缓存获取模型列表
	availableModels := h.geminiClient.GetAvailableModels()

	// 如果缓存为空，则从API获取
	if len(availableModels) == 0 {
		apiKey := h.keyManager.GetAvailableKey()
		if apiKey == "" {
			logger.Error("No available API keys for listing models")
			c.JSON(http.StatusServiceUnavailable, models.ErrorResponse{
				Error: models.ErrorDetail{
					Message: "No available API keys",
					Type:    "service_unavailable",
				},
			})
			return
		}

		ctx, cancel := context.WithTimeout(c.Request.Context(), 30*time.Second)
		defer cancel()

		models, err := h.geminiClient.ListAvailableModels(ctx, apiKey)
		if err != nil {
			logger.WithFields(map[string]interface{}{
				"error": err.Error(),
				"key":   apiKey[:8] + "...",
			}).Error("Failed to fetch models from API")

			c.JSON(http.StatusInternalServerError, models.ErrorResponse{
				Error: models.ErrorDetail{
					Message: "Failed to fetch models",
					Type:    "internal_error",
				},
			})
			return
		}

		availableModels = models
	}

	// 构建响应
	modelList := models.ModelList{
		Object: "list",
		Data:   make([]models.ModelInfo, 0, len(availableModels)),
	}

	now := time.Now().Unix()
	for _, model := range availableModels {
		// 检查模型是否被屏蔽
		isBlocked := false
		for _, blockedModel := range h.config.BlockedModels {
			if blockedModel == model {
				isBlocked = true
				break
			}
		}
		if isBlocked {
			continue
		}

		// 检查模型是否在白名单中
		if len(h.config.WhitelistModels) > 0 {
			inWhitelist := false
			for _, whitelistModel := range h.config.WhitelistModels {
				if whitelistModel == model {
					inWhitelist = true
					break
				}
			}
			if !inWhitelist {
				continue
			}
		}

		modelInfo := models.ModelInfo{
			ID:      model,
			Object:  "model",
			Created: now,
			OwnedBy: "google",
		}

		modelList.Data = append(modelList.Data, modelInfo)

		// 如果启用搜索模式，也添加搜索版本
		if h.config.SearchMode {
			searchModelInfo := models.ModelInfo{
				ID:      model + "-search",
				Object:  "model",
				Created: now,
				OwnedBy: "google",
			}
			modelList.Data = append(modelList.Data, searchModelInfo)
		}
	}

	logger.WithFields(map[string]interface{}{
		"count": len(modelList.Data),
	}).Info("Listed available models")

	c.JSON(http.StatusOK, modelList)
}
