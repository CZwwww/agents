package chains

import (
	"context"
	"testing"

	"github.com/CZwwww/agents/core"
	"github.com/CZwwww/agents/prompts"
)

func TestLLMChain(t *testing.T) {
	// 创建Mock LLM
	mockLLM := &MockLLM{
		responses: []string{"这是LLM的响应"},
		index:     0,
	}

	// 创建提示模板
	prompt := prompts.NewStringPromptTemplate("你是一个助手。用户说：{conversation}")

	// 创建工具
	tools := []core.Tool{
		NewMockTool("calculator", "计算器工具"),
		NewMockTool("weather", "天气工具"),
	}

	// 创建LLM链
	chain := NewLLMChain("test-chain", prompt, mockLLM, tools)

	// 测试基本属性
	if chain.GetName() != "test-chain" {
		t.Errorf("期望链名称 'test-chain'，得到 '%s'", chain.GetName())
	}

	// 测试处理
	ctx := context.Background()
	messages := []core.Message{
		{Role: "user", Content: "你好"},
	}

	result, err := chain.Process(ctx, messages, tools)
	if err != nil {
		t.Fatalf("链处理失败: %v", err)
	}

	if result == "" {
		t.Error("链处理结果为空")
	}
}

func TestSequentialChain(t *testing.T) {
	// 创建子链
	chain1 := NewMockChain("chain1")
	chain2 := NewMockChain("chain2")

	// 创建顺序链
	seqChain := NewSequentialChain("sequential-test", []Chain{chain1, chain2})

	if seqChain.GetName() != "sequential-test" {
		t.Errorf("期望顺序链名称 'sequential-test'，得到 '%s'", seqChain.GetName())
	}

	// 测试处理
	ctx := context.Background()
	messages := []core.Message{
		{Role: "user", Content: "测试消息"},
	}

	result, err := seqChain.Process(ctx, messages, []core.Tool{})
	if err != nil {
		t.Fatalf("顺序链处理失败: %v", err)
	}

	if result == "" {
		t.Error("顺序链处理结果为空")
	}
}

func TestParallelChain(t *testing.T) {
	// 创建子链
	chain1 := NewMockChain("chain1")
	chain2 := NewMockChain("chain2")

	// 创建并行链
	parChain := NewParallelChain("parallel-test", []Chain{chain1, chain2})

	if parChain.GetName() != "parallel-test" {
		t.Errorf("期望并行链名称 'parallel-test'，得到 '%s'", parChain.GetName())
	}

	// 测试处理
	ctx := context.Background()
	messages := []core.Message{
		{Role: "user", Content: "测试消息"},
	}

	result, err := parChain.Process(ctx, messages, []core.Tool{})
	if err != nil {
		t.Fatalf("并行链处理失败: %v", err)
	}

	if result == "" {
		t.Error("并行链处理结果为空")
	}
}

func TestConditionalChain(t *testing.T) {
	// 创建条件函数：如果消息包含"tool"则使用第一个链，否则使用第二个链
	condition := func(messages []core.Message) bool {
		if len(messages) > 0 {
			return contains(messages[len(messages)-1].Content, "tool")
		}
		return false
	}

	// 创建子链
	toolChain := NewMockChain("tool-chain")
	normalChain := NewMockChain("normal-chain")

	// 创建条件链
	condChain := NewConditionalChain("conditional-test", condition, toolChain, normalChain)

	if condChain.GetName() != "conditional-test" {
		t.Errorf("期望条件链名称 'conditional-test'，得到 '%s'", condChain.GetName())
	}

	// 测试处理 -
	ctx := context.Background()

	// 测试包含"tool"的消息
	messages1 := []core.Message{
		{Role: "user", Content: "我需要一个tool"},
	}
	result1, err := condChain.Process(ctx, messages1, []core.Tool{})
	if err != nil {
		t.Fatalf("条件链处理失败: %v", err)
	}
	if result1 == "" {
		t.Error("条件链处理结果为空")
	}

	// 测试不包含"tool"的消息
	messages2 := []core.Message{
		{Role: "user", Content: "这是普通消息"},
	}
	result2, err := condChain.Process(ctx, messages2, []core.Tool{})
	if err != nil {
		t.Fatalf("条件链处理失败: %v", err)
	}
	if result2 == "" {
		t.Error("条件链处理结果为空")
	}
}

func TestChainFactory(t *testing.T) {
	factory := NewChainFactory()

	// 测试创建各种链
	mockLLM := &MockLLM{responses: []string{"响应"}, index: 0}
	prompt := prompts.NewStringPromptTemplate("测试模板")
	tools := []core.Tool{NewMockTool("test", "测试工具")}

	// 创建LLM链
	llmChain := factory.CreateLLMChain("llm-test", prompt, mockLLM, tools)
	if llmChain.GetName() != "llm-test" {
		t.Errorf("LLM链名称错误")
	}

	// 创建ReAct链
	reactChain := factory.CreateReActChain("react-test", mockLLM, tools)
	if reactChain.GetName() != "react-test" {
		t.Errorf("ReAct链名称错误")
	}

	// 创建链条
	sequencChain := factory.CreateSequentialChain("seq-test", []Chain{llmChain})
	if sequencChain.GetName() != "seq-test" {
		t.Errorf("顺序链名称错误")
	}

	// 测试配置创建
	config := ChainConfig{
		Name:           "config-test",
		PromptTemplate: prompt,
		LLM:            mockLLM,
		Tools:          tools,
	}
	configChain := factory.CreateChainFromConfig(config)
	if configChain.GetName() != "config-test" {
		t.Errorf("配置链名称错误")
	}
}
