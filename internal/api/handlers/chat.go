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
	"github.com/google/uuid"
)

type ChatHandler struct {
	config       *config.Config
	geminiClient *gemini.Client
	keyManager   *apikey.Manager
}

func NewChatHandler(cfg *config.Config, geminiClient *gemini.Client, keyManager *apikey.Manager) *ChatHandler {
	return &ChatHandler{
		config:       cfg,
		geminiClient: geminiClient,
		keyManager:   keyManager,
	}
}

func (h *ChatHandler) ChatCompletions(c *gin.Context) {
	var request models.ChatCompletionRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		logger.WithFields(map[string]interface{}{
			"error": err.Error(),
		}).Error("Failed to bind request")

		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error: models.ErrorDetail{
				Message: "Invalid request format",
				Type:    "invalid_request_error",
			},
		})
		return
	}

	// 验证模型
	availableModels := h.geminiClient.GetAvailableModels()
	if len(availableModels) > 0 {
		modelValid := false
		for _, model := range availableModels {
			if model == request.Model {
				modelValid = true
				break
			}
		}
		if !modelValid {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{
				Error: models.ErrorDetail{
					Message: "Invalid model",
					Type:    "invalid_request_error",
				},
			})
			return
		}
	}

	// 检查模型黑名单
	for _, blockedModel := range h.config.BlockedModels {
		if blockedModel == request.Model {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{
				Error: models.ErrorDetail{
					Message: "Model is blocked",
					Type:    "invalid_request_error",
				},
			})
			return
		}
	}

	// 检查模型白名单
	if len(h.config.WhitelistModels) > 0 {
		modelInWhitelist := false
		for _, whitelistModel := range h.config.WhitelistModels {
			if whitelistModel == request.Model {
				modelInWhitelist = true
				break
			}
		}
		if !modelInWhitelist {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{
				Error: models.ErrorDetail{
					Message: "Model not in whitelist",
					Type:    "invalid_request_error",
				},
			})
			return
		}
	}

	// 获取API密钥
	apiKey := h.keyManager.GetAvailableKey()
	if apiKey == "" {
		logger.Error("No available API keys")
		c.JSON(http.StatusServiceUnavailable, models.ErrorResponse{
			Error: models.ErrorDetail{
				Message: "No available API keys",
				Type:    "service_unavailable",
			},
		})
		return
	}

	// 创建请求上下文
	ctx, cancel := context.WithTimeout(c.Request.Context(), 120*time.Second)
	defer cancel()

	// 生成请求ID
	requestID := "chatcmpl-" + uuid.New().String()

	logger.WithFields(map[string]interface{}{
		"request_id": requestID,
		"model":      request.Model,
		"stream":     request.Stream,
		"key":        apiKey[:8] + "...",
	}).Info("Processing chat completion request")

	// 处理流式请求
	if request.Stream {
		h.handleStreamRequest(c, ctx, &request, apiKey, requestID)
		return
	}

	// 处理非流式请求
	h.handleNonStreamRequest(c, ctx, &request, apiKey, requestID)
}

func (h *ChatHandler) handleNonStreamRequest(c *gin.Context, ctx context.Context, request *models.ChatCompletionRequest, apiKey, requestID string) {
	// 调用Gemini API
	geminiResp, err := h.geminiClient.ChatCompletion(
		ctx,
		apiKey,
		request,
		h.config.RandomString,
		h.config.RandomStringLength,
	)
	if err != nil {
		logger.WithFields(map[string]interface{}{
			"request_id": requestID,
			"error":      err.Error(),
			"key":        apiKey[:8] + "...",
		}).Error("Gemini API request failed")

		// 检查是否需要黑名单API密钥
		if isRateLimitError(err) {
			h.keyManager.BlacklistKey(apiKey, 10*time.Minute)
		}

		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error: models.ErrorDetail{
				Message: "Internal server error",
				Type:    "internal_error",
			},
		})
		return
	}

	// 转换为OpenAI格式
	response := h.geminiClient.ConvertGeminiToOpenAI(geminiResp, request.Model, requestID)

	logger.WithFields(map[string]interface{}{
		"request_id":        requestID,
		"prompt_tokens":     response.Usage.PromptTokens,
		"completion_tokens": response.Usage.CompletionTokens,
		"total_tokens":      response.Usage.TotalTokens,
	}).Info("Request completed successfully")

	c.JSON(http.StatusOK, response)
}

func (h *ChatHandler) handleStreamRequest(c *gin.Context, ctx context.Context, request *models.ChatCompletionRequest, apiKey, requestID string) {
	if h.config.FakeStreaming {
		// 假流式传输：先获取完整响应，然后分块发送
		h.handleFakeStreamRequest(c, ctx, request, apiKey, requestID)
		return
	}

	// 真实流式传输（需要实现SSE）
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("Access-Control-Allow-Origin", "*")

	// TODO: 实现真实的流式传输
	// 这需要调用Gemini的流式API并实现SSE格式输出

	// 暂时使用假流式传输
	h.handleFakeStreamRequest(c, ctx, request, apiKey, requestID)
}

func (h *ChatHandler) handleFakeStreamRequest(c *gin.Context, ctx context.Context, request *models.ChatCompletionRequest, apiKey, requestID string) {
	// 获取完整响应
	geminiResp, err := h.geminiClient.ChatCompletion(
		ctx,
		apiKey,
		request,
		h.config.RandomString,
		h.config.RandomStringLength,
	)
	if err != nil {
		logger.WithFields(map[string]interface{}{
			"request_id": requestID,
			"error":      err.Error(),
			"key":        apiKey[:8] + "...",
		}).Error("Gemini API request failed")

		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error: models.ErrorDetail{
				Message: "Internal server error",
				Type:    "internal_error",
			},
		})
		return
	}

	// 设置SSE头部
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("Access-Control-Allow-Origin", "*")

	// 转换为OpenAI格式
	response := h.geminiClient.ConvertGeminiToOpenAI(geminiResp, request.Model, requestID)

	// 模拟流式传输
	if len(response.Choices) > 0 && response.Choices[0].Message != nil {
		content := response.Choices[0].Message.Content.(string)
		chunkSize := 10 // 每次发送的字符数

		for i := 0; i < len(content); i += chunkSize {
			end := i + chunkSize
			if end > len(content) {
				end = len(content)
			}

			chunk := content[i:end]
			streamResponse := models.StreamingResponse{
				ID:      requestID,
				Object:  "chat.completion.chunk",
				Created: time.Now().Unix(),
				Model:   request.Model,
				Choices: []models.ChatCompletionChoice{
					{
						Index: 0,
						Delta: &models.ChatMessage{
							Role:    "assistant",
							Content: chunk,
						},
					},
				},
			}

			c.SSEvent("", streamResponse)
			c.Writer.Flush()

			// 模拟延迟
			time.Sleep(time.Duration(h.config.FakeStreamingInterval*100) * time.Millisecond)
		}

		// 发送结束标记
		endResponse := models.StreamingResponse{
			ID:      requestID,
			Object:  "chat.completion.chunk",
			Created: time.Now().Unix(),
			Model:   request.Model,
			Choices: []models.ChatCompletionChoice{
				{
					Index:        0,
					Delta:        &models.ChatMessage{},
					FinishReason: response.Choices[0].FinishReason,
				},
			},
		}
		c.SSEvent("", endResponse)
		c.Writer.Flush()
	}

	// 发送数据结束标记
	c.SSEvent("", "[DONE]")
	c.Writer.Flush()
}

func isRateLimitError(err error) bool {
	// 简单的错误检查，实际应该更详细
	return err != nil && (err.Error() == "rate limit exceeded" ||
		err.Error() == "quota exceeded")
}
