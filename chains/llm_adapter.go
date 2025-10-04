package chains

import (
	"context"

	_llm "github.com/CZwwww/agents/llm"
)

// LLMAdapter LLM适配器，用于桥接外部LLM实现
type LLMAdapter struct {
	llm _llm.LLM
}

// NewLLMAdapter 创建LLМ适配器
func NewLLMAdapter(llm _llm.LLM) *LLMAdapter {
	return &LLMAdapter{llm: llm}
}

// Generate 生成文本
func (la *LLMAdapter) Generate(ctx context.Context, prompt string) (string, error) {
	return la.llm.Generate(ctx, prompt)
}

// GetModelName 获取模型名称
func (la *LLMAdapter) GetModelName() string {
	return la.llm.GetModelName()
}

// GetMaxTokens 获取最大token数
func (la *LLMAdapter) GetMaxTokens() int {
	return la.llm.GetMaxTokens()
}

// GetTemperature 获取温度参数
func (la *LLMAdapter) GetTemperature() float64 {
	return la.llm.GetTemperature()
}

// MockLLMAdapter Mock LLM的适配器实现
type MockLLMAdapter struct {
	*LLMAdapter
}

// NewMockLLMAdapter 创建Mock LLM适配器
func NewMockLLMAdapter(config _llm.LLMConfig, responses []string) *MockLLMAdapter {
	mockLLM := _llm.NewMockLLM(config, responses)
	return &MockLLMAdapter{
		LLMAdapter: NewLLMAdapter(mockLLM),
	}
}

// QwenLLMAdapter Qwen LLM的适配器实现
type QwenLLMAdapter struct {
	*LLMAdapter
}

// NewQwenLLMAdapter 创建Qwen LLM适配器
func NewQwenLLMAdapter(config _llm.LLMConfig, endpointURL string) *QwenLLMAdapter {
	qwenLLM := _llm.NewQwenLLM(config, endpointURL)
	return &QwenLLMAdapter{
		LLMAdapter: NewLLMAdapter(qwenLLM),
	}
}

// SimpleLLMAdapter Simple LLM的适配器实现
type SimpleLLMAdapter struct {
	*LLMAdapter
}

// NewSimpleLLMAdapter 创建Simple LLM适配器
func NewSimpleLLMAdapter(config _llm.LLMConfig) *SimpleLLMAdapter {
	simpleLLM := _llm.NewSimpleLLM(config)
	return &SimpleLLMAdapter{
		LLMAdapter: NewLLMAdapter(simpleLLM),
	}
}
