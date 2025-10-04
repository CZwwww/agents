package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// LLM 大语言模型接口
type LLM interface {
	// Generate 生成文本
	Generate(ctx context.Context, prompt string) (string, error)

	// GetModelName 获取模型名称
	GetModelName() string

	// GetMaxTokens 获取最大token数
	GetMaxTokens() int

	// GetTemperature 获取温度参数
	GetTemperature() float64
}

// LLMConfig LLM配置
type LLMConfig struct {
	ModelName   string  `json:"model_name"`
	MaxTokens   int     `json:"max_tokens"`
	Temperature float64 `json:"temperature"`
	APIKey      string  `json:"api_key,omitempty"`
	BaseURL     string  `json:"base_url,omitempty"`
}

// BaseLLM LLM基础实现
type BaseLLM struct {
	config LLMConfig
}

// NewBaseLLM 创建基础LLM
func NewBaseLLM(config LLMConfig) *BaseLLM {
	return &BaseLLM{
		config: config,
	}
}

// GetModelName 获取模型名称
func (l *BaseLLM) GetModelName() string {
	return l.config.ModelName
}

// GetMaxTokens 获取最大token数
func (l *BaseLLM) GetMaxTokens() int {
	return l.config.MaxTokens
}

// GetTemperature 获取温度参数
func (l *BaseLLM) GetTemperature() float64 {
	return l.config.Temperature
}

// MockLLM 模拟LLM实现（用于测试和演示）
type MockLLM struct {
	*BaseLLM
	responses []string
	index     int
}

// NewMockLLM 创建模拟LLM
func NewMockLLM(config LLMConfig, responses []string) *MockLLM {
	return &MockLLM{
		BaseLLM:   NewBaseLLM(config),
		responses: responses,
		index:     0,
	}
}

// Generate 生成文本（模拟实现）
func (l *MockLLM) Generate(ctx context.Context, prompt string) (string, error) {
	if len(l.responses) == 0 {
		return fmt.Sprintf("MockLLM响应: %s", prompt), nil
	}

	response := l.responses[l.index%len(l.responses)]
	l.index++

	return response, nil
}

// SimpleLLM 简单LLM实现
type SimpleLLM struct {
	*BaseLLM
}

// NewSimpleLLM 创建简单LLM
func NewSimpleLLM(config LLMConfig) *SimpleLLM {
	return &SimpleLLM{
		BaseLLM: NewBaseLLM(config),
	}
}

// Generate 生成文本（简单实现）
func (l *SimpleLLM) Generate(ctx context.Context, prompt string) (string, error) {
	// 这是一个非常简单的实现，实际应用中应该调用真实的LLM API
	return fmt.Sprintf("基于提示 '%s' 的响应。这是一个简单的LLM实现。", prompt), nil
}

// LLMFactory LLM工厂
type LLMFactory struct{}

// CreateMockLLM 创建模拟LLM
func (f *LLMFactory) CreateMockLLM(responses []string) *MockLLM {
	config := LLMConfig{
		ModelName:   "mock-model",
		MaxTokens:   1000,
		Temperature: 0.7,
	}
	return NewMockLLM(config, responses)
}

// CreateSimpleLLM 创建简单LLM
func (f *LLMFactory) CreateSimpleLLM() *SimpleLLM {
	config := LLMConfig{
		ModelName:   "simple-model",
		MaxTokens:   1000,
		Temperature: 0.7,
	}
	return NewSimpleLLM(config)
}

// LLMChainConfig LLM链配置
type LLMChainConfig struct {
	LLMConfig
	PromptTemplate PromptTemplate
	Tools          []Tool
}

// QwenLLMRequest Qwen LLM请求结构
type QwenLLMRequest struct {
	Messages          []Message `json:"messages"`
	Model             string    `json:"model"`
	SkipSpecialTokens bool      `json:"skip_special_tokens"`
	Stream            bool      `json:"stream"`
}

// QwenLLMResponse Qwen LLM响应结构
type QwenLLMResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
		Type    string `json:"type"`
	} `json:"error,omitempty"`
}

// QwenLLM Qwen LLM实现
type QwenLLM struct {
	*BaseLLM
	client      *http.Client
	endpointURL string
	apiKey      string
}

// NewQwenLLM 创建Qwen LLM
func NewQwenLLM(config LLMConfig, endpointURL string) *QwenLLM {
	return &QwenLLM{
		BaseLLM:     NewBaseLLM(config),
		client:      &http.Client{Timeout: 30 * time.Second},
		endpointURL: endpointURL,
		apiKey:      config.APIKey,
	}
}

// Generate 生成文本（Qwen实现）
func (l *QwenLLM) Generate(ctx context.Context, prompt string) (string, error) {
	// 将单个prompt转换为messages格式
	messages := []Message{
		{Role: "user", Content: prompt},
	}

	return l.GenerateWithMessages(ctx, messages)
}

// GenerateWithMessages 根据messages格式生成文本
func (l *QwenLLM) GenerateWithMessages(ctx context.Context, messages []Message) (string, error) {
	request := QwenLLMRequest{
		Messages:          messages,
		Model:             l.config.ModelName,
		SkipSpecialTokens: false,
		Stream:            false,
	}

	// 序列化请求
	requestBody, err := json.Marshal(request)
	if err != nil {
		return "", fmt.Errorf("序列化请求失败: %w", err)
	}

	// 构建HTTP请求
	req, err := http.NewRequestWithContext(ctx, "POST", l.endpointURL, bytes.NewBuffer(requestBody))
	if err != nil {
		return "", fmt.Errorf("创建HTTP请求失败: %w", err)
	}

	// 设置请求头
	req.Header.Set("Content-Type", "application/json")
	if l.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+l.apiKey)
	}

	// 发送请求
	resp, err := l.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("发送请求失败: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("读取响应失败: %w", err)
	}

	// 检查HTTP状态码
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("API调用失败，状态码: %d, 响应: %s", resp.StatusCode, string(respBody))
	}

	// 解析响应
	var apiResp QwenLLMResponse
	if err := json.Unmarshal(respBody, &apiResp); err != nil {
		return "", fmt.Errorf("解析响应失败: %w", err)
	}

	// 检查是否有错误
	if apiResp.Error != nil {
		return "", fmt.Errorf("API错误: %s", apiResp.Error.Message)
	}

	// 提取生成的文本
	if len(apiResp.Choices) == 0 {
		return "", fmt.Errorf("API响应中没有生成内容")
	}

	return apiResp.Choices[0].Message.Content, nil
}

// CreateQwenLLM 创建Qwen LLM
func (f *LLMFactory) CreateQwenLLM(config LLMConfig, endpointURL string) *QwenLLM {
	return NewQwenLLM(config, endpointURL)
}

// CreateLLMChain 创建LLM链
func (f *LLMFactory) CreateLLMChain(name string, config LLMChainConfig) *LLMChain {
	var llm LLM

	// 根据配置创建相应的LLM
	if config.ModelName == "mock" {
		llm = f.CreateMockLLM([]string{
			"这是一个模拟的LLM响应。",
			"我理解了你的请求。",
			"让我来帮助你解决这个问题。",
		})
	} else if config.ModelName == "Qwen" || config.ModelName == "qwen" {
		// 创建Qwen LLM
		llm = f.CreateQwenLLM(config.LLMConfig, config.BaseURL)
	} else {
		llm = f.CreateSimpleLLM()
	}

	// 使用默认提示模板如果没有提供
	if config.PromptTemplate == nil {
		config.PromptTemplate = DefaultPromptTemplate
	}

	return NewLLMChain(name, config.PromptTemplate, llm, config.Tools)
}

// Message 消息结构（临时定义，实际应该从core包导入）
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// PromptTemplate 提示模板接口（临时定义，实际应该从prompts包导入）
type PromptTemplate interface {
	Format(messages []Message) string
	GetTemplate() string
	SetTemplate(template string) error
}

// Tool 工具接口（临时定义，实际应该从tools包导入）
type Tool interface {
	Name() string
	Description() string
	Execute(ctx context.Context, input interface{}) (interface{}, error)
	GetSchema() map[string]interface{}
}

// LLMChain LLM链（临时定义，实际应该从chains包导入）
type LLMChain struct {
	name     string
	prompt   PromptTemplate
	llm      LLM
	tools    []Tool
	toolMode bool
}

// NewLLMChain 创建LLM链（临时实现）
func NewLLMChain(name string, prompt PromptTemplate, llm LLM, tools []Tool) *LLMChain {
	return &LLMChain{
		name:     name,
		prompt:   prompt,
		llm:      llm,
		tools:    tools,
		toolMode: len(tools) > 0,
	}
}

// DefaultPromptTemplate 默认提示模板（临时定义）
var DefaultPromptTemplate PromptTemplate
