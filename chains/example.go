package chains

import (
	"context"
	"fmt"

	"github.com/CZwwww/agents/core"
	"github.com/CZwwww/agents/prompts"
)

// MockLLM 模拟LLM实现（用于测试）
type MockLLM struct {
	responses []string
	index     int
}

// Generate 生成文本
func (m *MockLLM) Generate(ctx context.Context, prompt string) (string, error) {
	if len(m.responses) == 0 {
		return "MockLLM响应: " + prompt, nil
	}
	response := m.responses[m.index%len(m.responses)]
	m.index++
	return response, nil
}

// GetModelName 获取模型名称
func (m *MockLLM) GetModelName() string {
	return "mock-model"
}

// GetMaxTokens 获取最大token数
func (m *MockLLM) GetMaxTokens() int {
	return 1000
}

// GetTemperature 获取温度参数
func (m *MockLLM) GetTemperature() float64 {
	return 0.7
}

// MockTool 模拟工具实现（用于测试）
type MockTool struct {
	name        string
	description string
}

func NewMockTool(name, description string) *MockTool {
	return &MockTool{
		name:        name,
		description: description,
	}
}

func (m *MockTool) Name() string {
	return m.name
}

func (m *MockTool) Description() string {
	return m.description
}

func (m *MockTool) Execute(ctx context.Context, input core.ToolInput) (core.ToolOutput, error) {
	return core.ToolOutput{
		Content: "模拟工具执行结果: " + input.Name,
	}, nil
}

func (m *MockTool) GetSchema() map[string]interface{} {
	return map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"input": map[string]interface{}{
				"type":        "string",
				"description": "输入参数",
			},
		},
	}
}

// MockChain 模拟链实现（用于测试）
type MockChain struct {
	name string
}

func NewMockChain(name string) *MockChain {
	return &MockChain{name: name}
}

func (m *MockChain) GetName() string {
	return m.name
}

func (m *MockChain) Process(ctx context.Context, messages []core.Message, tools []core.Tool) (string, error) {
	return "MockChain输出: " + messages[len(messages)-1].Content, nil
}

// contains 检查字符串是否包含子串（辅助函数）
func contains(s, substr string) bool {
	if substr == "" {
		return true
	}
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// ExampleBasicLLMChain 基本LLM链示例
func ExampleBasicLLMChain() {
	// 创建LLM（使用Mock实现）
	mockLLM := &MockLLM{
		responses: []string{"你好！我是一个AI助手，很高兴为您服务。"},
		index:     0,
	}

	// 创建提示模板
	prompt := prompts.NewStringPromptTemplate("用户询问：{conversation}\n请友好地回应用户的问题。")

	// 创建LLM链
	chain := NewLLMChain("basic-chain", prompt, mockLLM, []core.Tool{})

	// 执行链
	ctx := context.Background()
	messages := []core.Message{
		{Role: "user", Content: "你好"},
	}

	result, err := chain.Process(ctx, messages, []core.Tool{})
	if err != nil {
		fmt.Printf("链执行失败: %v\n", err)
		return
	}

	fmt.Printf("链执行结果: %s\n", result)
}

// ExampleReActChain ReAct链示例
func ExampleReActChain() {
	// 创建LLM（使用Mock实现）
	mockLLM := &MockLLM{
		responses: []string{
			"Thought: 用户需要计算数学表达式\nAction: calculator\nAction Input: {\"expression\": \"2+3*4\"}",
			"Thought: 我已经得到了计算结果，现在可以提供最终答案\nFinal Answer: 计算结果为 14",
		},
		index: 0,
	}

	// 创建工具
	tools := []core.Tool{
		createCalculatorTool(),
	}

	// 创建ReAct链
	reactPrompt := prompts.NewReActPromptTemplate(tools)
	reactChain := NewLLMChain("react-chain", reactPrompt, mockLLM, tools)

	// 执行链
	ctx := context.Background()
	messages := []core.Message{
		{Role: "user", Content: "计算 2+3*4 的结果"},
	}

	result, err := reactChain.Process(ctx, messages, tools)
	if err != nil {
		fmt.Printf("ReAct链执行失败: %v\n", err)
		return
	}

	fmt.Printf("ReAct链执行结果: %s\n", result)
}

// ExampleSequentialChain 顺序链示例
func ExampleSequentialChain() {
	// 创建子链
	analysisChain := NewMockChain("analysis")
	summarizeChain := NewMockChain("summarize")

	// 创建顺序链
	sequentialChain := NewSequentialChain("analysis-summarize", []Chain{
		analysisChain,
		summarizeChain,
	})

	// 执行链
	ctx := context.Background()
	messages := []core.Message{
		{Role: "user", Content: "请分析这段文本：这是一个测试文档。"},
	}

	result, err := sequentialChain.Process(ctx, messages, []core.Tool{})
	if err != nil {
		fmt.Printf("顺序链执行失败: %v\n", err)
		return
	}

	fmt.Printf("顺序链执行结果: %s\n", result)
}

// ExampleParallelChain 并行链示例
func ExampleParallelChain() {
	// 创建子链
	sentimentChain := NewMockChain("sentiment")
	keywordChain := NewMockChain("keyword")

	// 创建并行链
	parallelChain := NewParallelChain("sentiment-keyword", []Chain{
		sentimentChain,
		keywordChain,
	})

	// 执行链
	ctx := context.Background()
	messages := []core.Message{
		{Role: "user", Content: "分析这则新闻的情感倾向和关键词"},
	}

	result, err := parallelChain.Process(ctx, messages, []core.Tool{})
	if err != nil {
		fmt.Printf("并行链执行失败: %v\n", err)
		return
	}

	fmt.Printf("并行链执行结果: %s\n", result)
}

// ExampleConditionalChain 条件链示例
func ExampleConditionalChain() {
	// 创建条件：如果消息包含"计算"，则使用计算 chain，否则使用对话 chain
	condition := func(messages []core.Message) bool {
		if len(messages) > 0 {
			content := messages[len(messages)-1].Content
			return contains(content, "计算") || contains(content, "数学")
		}
		return false
	}

	// 创建子链
	fmt.Println("创建子链...")
	calculationChain := NewMockChain("calculation")
	chatChain := NewMockChain("chat")

	// 创建条件链
	fmt.Println("创建条件链...")
	conditionalChain := NewConditionalChain("smart-router", condition, calculationChain, chatChain)

	// 测试包含计算的请求
	fmt.Println("测试计算请求...")
	ctx := context.Background()
	calcMessages := []core.Message{
		{Role: "user", Content: "请计算 5+3 的结果"},
	}

	result1, err := conditionalChain.Process(ctx, calcMessages, []core.Tool{})
	if err != nil {
		fmt.Printf("条件链(计算)执行失败: %v\n", err)
		return
	}
	fmt.Printf("条件链(计算)执行结果: %s\n", result1)

	// 测试普通对话请求
	fmt.Println("测试普通对话请求...")
	chatMessages := []core.Message{
		{Role: "user", Content: "你好，今天天气怎么样？"},
	}

	result2, err := conditionalChain.Process(ctx, chatMessages, []core.Tool{})
	if err != nil {
		fmt.Printf("条件链(对话)执行失败: %v\n", err)
		return
	}
	fmt.Printf("条件链(对话)执行结果: %s\n", result2)
}

// ExampleChainFactory 链工厂示例
func ExampleChainFactory() {
	// 创建工厂
	factory := NewChainFactory()

	// 创建LLM和工具
	mockLLM := &MockLLM{
		responses: []string{"使用工厂创建的链的响应"},
		index:     0,
	}
	tools := []core.Tool{createCalculatorTool()}

	// 使用工厂创建各种链
	fmt.Println("创建普通LLM链...")
	llmChain := factory.CreateLLMChain(
		"factory-llm",
		prompts.NewStringPromptTemplate("用户：{conversation}"),
		mockLLM,
		tools,
	)

	fmt.Println("创建ReAct链...")
	reactChain := factory.CreateReActChain("factory-react", mockLLM, tools)

	fmt.Println("创建顺序链...")
	seqChain := factory.CreateSequentialChain("factory-seq", []Chain{llmChain, reactChain})

	// 测试链的执行
	ctx := context.Background()
	messages := []core.Message{
		{Role: "user", Content: "测试工厂创建的链"},
	}

	result, err := seqChain.Process(ctx, messages, tools)
	if err != nil {
		fmt.Printf("工厂链执行失败: %v\n", err)
		return
	}

	fmt.Printf("工厂链执行结果: %s\n", result)
}

// 辅助函数：创建计算器工具
func createCalculatorTool() core.Tool {
	return NewMockTool("calculator", "数学计算工具")
}
