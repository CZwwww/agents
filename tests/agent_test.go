package tests

import (
	"context"
	"testing"
	"time"

	"github.com/CZwwww/agents/core"
	"github.com/CZwwww/agents/memory"
)

func TestBaseAgent(t *testing.T) {
	// 创建记忆管理器
	mem := memory.NewConversationBufferMemory(10)

	// 创建基础Agent
	agent := core.NewBaseAgent("test-agent", mem, []core.Tool{}, nil)

	// 测试基本信息
	if agent.GetName() != "test-agent" {
		t.Errorf("期望Agent名称 'test-agent'，得到 '%s'", agent.GetName())
	}

	if agent.GetMemory() == nil {
		t.Error("记忆管理器不应为nil")
	}

	if len(agent.GetTools()) != 0 {
		t.Errorf("期望0个工具，得到%d个", len(agent.GetTools()))
	}
}

func TestAgentWithMemory(t *testing.T) {
	// 创建记忆管理器
	memory := memory.NewConversationBufferMemory(5)

	// 创建基础Agent
	agent := core.NewBaseAgent("test-agent", memory, []core.Tool{}, nil)

	// 测试运行
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	input := "测试消息"
	response, err := agent.Run(ctx, input)
	if err != nil {
		t.Errorf("Agent运行失败: %v", err)
	}

	if response == "" {
		t.Error("Agent响应不应为空")
	}

	// 检查记忆
	messages := memory.GetMessages()
	if len(messages) != 2 { // 用户消息 + 助手响应
		t.Errorf("期望2条消息，得到%d条", len(messages))
	}

	if messages[0].Content != input {
		t.Errorf("用户消息不匹配，期望 '%s'，得到 '%s'", input, messages[0].Content)
	}
}
