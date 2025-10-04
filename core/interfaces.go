package core

import (
	"context"
)

// Memory 记忆接口
type Memory interface {
	// AddMessage 添加消息
	AddMessage(message Message) error

	// GetMessages 获取所有消息
	GetMessages() []Message

	// GetMessagesByRole 根据角色获取消息
	GetMessagesByRole(role string) []Message

	// Clear 清空记忆
	Clear() error

	// GetLastMessages 获取最后N条消息
	GetLastMessages(n int) []Message

	// SearchMessages 搜索消息
	SearchMessages(query string) []Message
}

// Tool 工具接口
type Tool interface {
	// Name 工具名称
	Name() string

	// Description 工具描述
	Description() string

	// Execute 执行工具
	Execute(ctx context.Context, input ToolInput) (ToolOutput, error)

	// GetSchema 获取工具模式
	GetSchema() map[string]interface{}
}

// ToolInput 工具输入
type ToolInput struct {
	Name  string                 `json:"name"`
	Args  map[string]interface{} `json:"args"`
	Input string                 `json:"input,omitempty"`
}

// ToolOutput 工具输出
type ToolOutput struct {
	Content string                 `json:"content"`
	Data    map[string]interface{} `json:"data,omitempty"`
	Error   error                  `json:"error,omitempty"`
}

// Chain 链式处理器接口
type Chain interface {
	// Process 处理消息
	Process(ctx context.Context, messages []Message, tools []Tool) (string, error)

	// GetName 获取链名称
	GetName() string
}
