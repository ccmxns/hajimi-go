package models

import "encoding/json"

// ChatCompletionRequest OpenAI格式的聊天完成请求
type ChatCompletionRequest struct {
	Model            string        `json:"model"`
	Messages         []ChatMessage `json:"messages"`
	Temperature      float64       `json:"temperature,omitempty"`
	TopP             *float64      `json:"top_p,omitempty"`
	TopK             *float64      `json:"top_k,omitempty"`
	N                int           `json:"n,omitempty"`
	Stream           bool          `json:"stream,omitempty"`
	Stop             interface{}   `json:"stop,omitempty"`
	MaxTokens        *int          `json:"max_tokens,omitempty"`
	PresencePenalty  *float64      `json:"presence_penalty,omitempty"`
	FrequencyPenalty *float64      `json:"frequency_penalty,omitempty"`
	Seed             *int          `json:"seed,omitempty"`
	LogProbs         *int          `json:"logprobs,omitempty"`
	ResponseLogProbs *bool         `json:"response_logprobs,omitempty"`
	ThinkingBudget   *int          `json:"thinking_budget,omitempty"`
	ReasoningEffort  *string       `json:"reasoning_effort,omitempty"`
	Tools            []Tool        `json:"tools,omitempty"`
	ToolChoice       interface{}   `json:"tool_choice,omitempty"`
}

// ChatMessage 聊天消息
type ChatMessage struct {
	Role       string      `json:"role"`
	Content    interface{} `json:"content"`
	Name       *string     `json:"name,omitempty"`
	ToolCalls  []ToolCall  `json:"tool_calls,omitempty"`
	ToolCallID *string     `json:"tool_call_id,omitempty"`
}

// Tool 工具定义
type Tool struct {
	Type     string       `json:"type"`
	Function ToolFunction `json:"function"`
}

// ToolFunction 工具函数定义
type ToolFunction struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Parameters  json.RawMessage `json:"parameters"`
}

// ToolCall 工具调用
type ToolCall struct {
	ID       string       `json:"id"`
	Type     string       `json:"type"`
	Function FunctionCall `json:"function"`
}

// FunctionCall 函数调用
type FunctionCall struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

// ChatRequestGemini Gemini格式的请求
type ChatRequestGemini struct {
	Contents           []GeminiContent   `json:"contents"`
	SystemInstruction  *GeminiContent    `json:"system_instruction,omitempty"`
	SystemInstructions *GeminiContent    `json:"systemInstruction,omitempty"` // 兼容不同字段名
	SafetySettings     []SafetySetting   `json:"safetySettings,omitempty"`
	GenerationConfig   *GenerationConfig `json:"generationConfig,omitempty"`
	Tools              []GeminiTool      `json:"tools,omitempty"`
}

// GeminiContent Gemini内容
type GeminiContent struct {
	Role  string       `json:"role,omitempty"`
	Parts []GeminiPart `json:"parts"`
}

// GeminiPart Gemini内容部分
type GeminiPart struct {
	Text             *string                 `json:"text,omitempty"`
	Thought          *string                 `json:"thought,omitempty"`
	InlineData       *InlineData             `json:"inlineData,omitempty"`
	FileData         *FileData               `json:"fileData,omitempty"`
	FunctionCall     *GeminiFunctionCall     `json:"functionCall,omitempty"`
	FunctionResponse *GeminiFunctionResponse `json:"functionResponse,omitempty"`
}

// InlineData 内联数据
type InlineData struct {
	MimeType string `json:"mimeType"`
	Data     string `json:"data"`
}

// FileData 文件数据
type FileData struct {
	MimeType string `json:"mimeType"`
	FileURI  string `json:"fileUri"`
}

// GeminiFunctionCall Gemini函数调用
type GeminiFunctionCall struct {
	Name string                 `json:"name"`
	Args map[string]interface{} `json:"args"`
}

// GeminiFunctionResponse Gemini函数响应
type GeminiFunctionResponse struct {
	Name     string                 `json:"name"`
	Response map[string]interface{} `json:"response"`
}

// SafetySetting 安全设置
type SafetySetting struct {
	Category  string `json:"category"`
	Threshold string `json:"threshold"`
}

// GenerationConfig 生成配置
type GenerationConfig struct {
	Temperature      *float64    `json:"temperature,omitempty"`
	TopP             *float64    `json:"topP,omitempty"`
	TopK             *int        `json:"topK,omitempty"`
	MaxOutputTokens  *int        `json:"maxOutputTokens,omitempty"`
	CandidateCount   *int        `json:"candidateCount,omitempty"`
	StopSequences    []string    `json:"stopSequences,omitempty"`
	ResponseMimeType *string     `json:"responseMimeType,omitempty"`
	ResponseSchema   interface{} `json:"responseSchema,omitempty"`
	Seed             *int        `json:"seed,omitempty"`
}

// GeminiTool Gemini工具
type GeminiTool struct {
	FunctionDeclarations  []GeminiFunctionDeclaration `json:"functionDeclarations,omitempty"`
	GoogleSearchRetrieval interface{}                 `json:"googleSearchRetrieval,omitempty"`
}

// GeminiFunctionDeclaration Gemini函数声明
type GeminiFunctionDeclaration struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Parameters  json.RawMessage `json:"parameters"`
}

// AIRequest AI请求包装器
type AIRequest struct {
	Payload    *ChatRequestGemini `json:"payload,omitempty"`
	Model      *string            `json:"model,omitempty"`
	Stream     bool               `json:"stream,omitempty"`
	FormatType *string            `json:"format_type,omitempty"`
}
