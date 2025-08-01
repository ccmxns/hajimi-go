package gemini

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"strings"
	"time"

	"hajimi-go/internal/models"
)

const (
	GeminiAPIBase = "https://generativelanguage.googleapis.com"
)

type Client struct {
	httpClient      *http.Client
	availableModels []string
}

func NewClient() *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: 120 * time.Second,
		},
		availableModels: []string{},
	}
}

func (c *Client) ListAvailableModels(ctx context.Context, apiKey string) ([]string, error) {
	url := fmt.Sprintf("%s/v1beta/models?key=%s", GeminiAPIBase, apiKey)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, string(body))
	}

	var response struct {
		Models []struct {
			Name string `json:"name"`
		} `json:"models"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	models := make([]string, 0, len(response.Models))
	for _, model := range response.Models {
		// 移除"models/"前缀
		name := strings.TrimPrefix(model.Name, "models/")
		models = append(models, name)
	}

	c.availableModels = models
	return models, nil
}

func (c *Client) GetAvailableModels() []string {
	return c.availableModels
}

func (c *Client) SetAvailableModels(models []string) {
	c.availableModels = models
}

func (c *Client) ChatCompletion(ctx context.Context, apiKey string, request *models.ChatCompletionRequest, randomStringEnabled bool, randomStringLength int) (*models.ChatResponseGemini, error) {
	// 转换OpenAI格式到Gemini格式
	geminiReq, err := c.convertToGeminiRequest(request, randomStringEnabled, randomStringLength)
	if err != nil {
		return nil, fmt.Errorf("failed to convert request: %w", err)
	}

	// 构建URL
	model := request.Model
	if strings.Contains(model, "-search") {
		model = strings.Replace(model, "-search", "", 1)
	}

	url := fmt.Sprintf("%s/v1beta/models/%s:generateContent?key=%s", GeminiAPIBase, model, apiKey)

	// 序列化请求
	reqBody, err := json.Marshal(geminiReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// 创建HTTP请求
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(reqBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	// 发送请求
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, string(body))
	}

	// 解析响应
	var geminiResp models.ChatResponseGemini
	if err := json.Unmarshal(body, &geminiResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &geminiResp, nil
}

func (c *Client) convertToGeminiRequest(req *models.ChatCompletionRequest, randomStringEnabled bool, randomStringLength int) (*models.ChatRequestGemini, error) {
	geminiReq := &models.ChatRequestGemini{
		Contents: make([]models.GeminiContent, 0),
	}

	// 处理系统消息
	var systemInstruction *models.GeminiContent
	var userMessages []models.ChatMessage

	for _, msg := range req.Messages {
		if msg.Role == "system" {
			if systemInstruction == nil {
				systemInstruction = &models.GeminiContent{
					Parts: []models.GeminiPart{},
				}
			}

			if contentStr, ok := msg.Content.(string); ok {
				systemInstruction.Parts = append(systemInstruction.Parts, models.GeminiPart{
					Text: &contentStr,
				})
			}
		} else {
			userMessages = append(userMessages, msg)
		}
	}

	if systemInstruction != nil {
		geminiReq.SystemInstruction = systemInstruction
	}

	// 转换用户消息
	for _, msg := range userMessages {
		geminiContent := models.GeminiContent{
			Role:  convertRole(msg.Role),
			Parts: []models.GeminiPart{},
		}

		// 处理消息内容
		switch content := msg.Content.(type) {
		case string:
			text := content
			// 添加随机字符串
			if randomStringEnabled && msg.Role == "user" {
				randomStr := generateRandomString(randomStringLength)
				text = content + "\n\n" + randomStr
			}
			geminiContent.Parts = append(geminiContent.Parts, models.GeminiPart{
				Text: &text,
			})
		case []interface{}:
			// 处理多模态内容
			for _, part := range content {
				if partMap, ok := part.(map[string]interface{}); ok {
					geminiPart := models.GeminiPart{}

					if partType, exists := partMap["type"]; exists {
						switch partType {
						case "text":
							if text, exists := partMap["text"]; exists {
								if textStr, ok := text.(string); ok {
									geminiPart.Text = &textStr
								}
							}
						case "image_url":
							// 处理图像URL
							if imageURL, exists := partMap["image_url"]; exists {
								if urlMap, ok := imageURL.(map[string]interface{}); ok {
									if url, exists := urlMap["url"]; exists {
										if urlStr, ok := url.(string); ok {
											// 这里需要根据实际情况处理图像数据
											// 暂时跳过图像处理
											continue
										}
									}
								}
							}
						}
					}

					if geminiPart.Text != nil {
						geminiContent.Parts = append(geminiContent.Parts, geminiPart)
					}
				}
			}
		}

		// 处理函数调用
		if len(msg.ToolCalls) > 0 {
			for _, toolCall := range msg.ToolCalls {
				var args map[string]interface{}
				if err := json.Unmarshal([]byte(toolCall.Function.Arguments), &args); err == nil {
					geminiContent.Parts = append(geminiContent.Parts, models.GeminiPart{
						FunctionCall: &models.GeminiFunctionCall{
							Name: toolCall.Function.Name,
							Args: args,
						},
					})
				}
			}
		}

		geminiReq.Contents = append(geminiReq.Contents, geminiContent)
	}

	// 设置生成配置
	if req.Temperature != 0 || req.TopP != nil || req.TopK != nil || req.MaxTokens != nil {
		geminiReq.GenerationConfig = &models.GenerationConfig{}

		if req.Temperature != 0 {
			geminiReq.GenerationConfig.Temperature = &req.Temperature
		}
		if req.TopP != nil {
			geminiReq.GenerationConfig.TopP = req.TopP
		}
		if req.TopK != nil {
			topK := int(*req.TopK)
			geminiReq.GenerationConfig.TopK = &topK
		}
		if req.MaxTokens != nil {
			geminiReq.GenerationConfig.MaxOutputTokens = req.MaxTokens
		}
	}

	// 处理工具
	if len(req.Tools) > 0 {
		geminiTools := make([]models.GeminiTool, 0)
		for _, tool := range req.Tools {
			if tool.Type == "function" {
				geminiTool := models.GeminiTool{
					FunctionDeclarations: []models.GeminiFunctionDeclaration{
						{
							Name:        tool.Function.Name,
							Description: tool.Function.Description,
							Parameters:  tool.Function.Parameters,
						},
					},
				}
				geminiTools = append(geminiTools, geminiTool)
			}
		}
		geminiReq.Tools = geminiTools
	}

	return geminiReq, nil
}

func convertRole(role string) string {
	switch role {
	case "assistant":
		return "model"
	case "user":
		return "user"
	default:
		return "user"
	}
}

func generateRandomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	result := make([]byte, length)

	for i := range result {
		num, _ := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		result[i] = charset[num.Int64()]
	}

	return string(result)
}

func (c *Client) ConvertGeminiToOpenAI(geminiResp *models.ChatResponseGemini, model string, requestID string) *models.ChatCompletionResponse {
	response := &models.ChatCompletionResponse{
		ID:      requestID,
		Object:  "chat.completion",
		Created: time.Now().Unix(),
		Model:   model,
		Choices: make([]models.ChatCompletionChoice, 0),
		Usage:   models.Usage{},
	}

	// 处理使用情况
	if geminiResp.UsageMetadata != nil {
		response.Usage = models.Usage{
			PromptTokens:     geminiResp.UsageMetadata.PromptTokenCount,
			CompletionTokens: geminiResp.UsageMetadata.CandidatesTokenCount,
			TotalTokens:      geminiResp.UsageMetadata.TotalTokenCount,
		}
	}

	// 处理候选响应
	for i, candidate := range geminiResp.Candidates {
		choice := models.ChatCompletionChoice{
			Index: i,
			Message: &models.ChatMessage{
				Role:    "assistant",
				Content: "",
			},
		}

		// 提取文本内容
		var content strings.Builder
		var functionCalls []models.ToolCall

		for _, part := range candidate.Content.Parts {
			if part.Text != nil {
				content.WriteString(*part.Text)
			}
			if part.FunctionCall != nil {
				// 转换函数调用
				argsBytes, _ := json.Marshal(part.FunctionCall.Args)
				functionCall := models.ToolCall{
					ID:   generateRandomString(8),
					Type: "function",
					Function: models.FunctionCall{
						Name:      part.FunctionCall.Name,
						Arguments: string(argsBytes),
					},
				}
				functionCalls = append(functionCalls, functionCall)
			}
		}

		choice.Message.Content = content.String()
		if len(functionCalls) > 0 {
			choice.Message.ToolCalls = functionCalls
		}

		// 设置完成原因
		if candidate.FinishReason != "" {
			finishReason := convertFinishReason(candidate.FinishReason)
			choice.FinishReason = &finishReason
		}

		response.Choices = append(response.Choices, choice)
	}

	return response
}

func convertFinishReason(geminiReason string) string {
	switch geminiReason {
	case "STOP":
		return "stop"
	case "MAX_TOKENS":
		return "length"
	case "SAFETY":
		return "content_filter"
	case "RECITATION":
		return "content_filter"
	default:
		return "stop"
	}
}
