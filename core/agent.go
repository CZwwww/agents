package core

import (
	"context"
	"fmt"
)

// Agent 核心Agent接口
type Agent interface {
	// Run 执行Agent的主要逻辑
	Run(ctx context.Context, input string) (string, error)

	// GetMemory 获取记忆管理器
	GetMemory() Memory

	// GetTools 获取工具列表
	GetTools() []Tool

	// GetName 获取Agent名称
	GetName() string
}

// BaseAgent Agent的基础实现
type BaseAgent struct {
	Name   string
	Memory Memory
	Tools  []Tool
	Chain  Chain
}

// NewBaseAgent 创建基础Agent
func NewBaseAgent(name string, memory Memory, tools []Tool, chain Chain) *BaseAgent {
	return &BaseAgent{
		Name:   name,
		Memory: memory,
		Tools:  tools,
		Chain:  chain,
	}
}

// GetName 获取Agent名称
func (a *BaseAgent) GetName() string {
	return a.Name
}

// GetMemory 获取记忆管理器
func (a *BaseAgent) GetMemory() Memory {
	return a.Memory
}

// GetTools 获取工具列表
func (a *BaseAgent) GetTools() []Tool {
	return a.Tools
}

// Run 执行Agent逻辑
func (a *BaseAgent) Run(ctx context.Context, input string) (string, error) {
	// 将用户输入添加到记忆中
	if a.Memory != nil {
		err := a.Memory.AddMessage(Message{
			Role:    "user",
			Content: input,
		})
		if err != nil {
			return "", fmt.Errorf("添加消息到记忆失败: %w", err)
		}
	}

	// 获取历史消息
	var messages []Message
	if a.Memory != nil {
		messages = a.Memory.GetMessages()
	}

	// 如果有链式处理器，使用链式处理
	if a.Chain != nil {
		result, err := a.Chain.Process(ctx, messages, a.Tools)
		if err != nil {
			return "", fmt.Errorf("链式处理失败: %w", err)
		}

		// 将结果添加到记忆中
		if a.Memory != nil {
			err = a.Memory.AddMessage(Message{
				Role:    "assistant",
				Content: result,
			})
			if err != nil {
				return "", fmt.Errorf("添加响应到记忆失败: %w", err)
			}
		}

		return result, nil
	}

	// 如果没有链式处理器，返回简单响应
	response := fmt.Sprintf("Agent %s 收到消息: %s", a.Name, input)

	// 将响应添加到记忆中
	if a.Memory != nil {
		err := a.Memory.AddMessage(Message{
			Role:    "assistant",
			Content: response,
		})
		if err != nil {
			return "", fmt.Errorf("添加响应到记忆失败: %w", err)
		}
	}

	return response, nil
}
