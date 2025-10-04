package memory

import (
	"strings"
	"sync"

	"github.com/CZwwww/agents/core"
)

// Memory 记忆接口
type Memory interface {
	// AddMessage 添加消息
	AddMessage(message core.Message) error

	// GetMessages 获取所有消息
	GetMessages() []core.Message

	// GetMessagesByRole 根据角色获取消息
	GetMessagesByRole(role string) []core.Message

	// Clear 清空记忆
	Clear() error

	// GetLastMessages 获取最后N条消息
	GetLastMessages(n int) []core.Message

	// SearchMessages 搜索消息
	SearchMessages(query string) []core.Message
}

// ConversationBufferMemory 对话缓冲区记忆
type ConversationBufferMemory struct {
	messages []core.Message
	maxSize  int
	mu       sync.RWMutex
}

// NewConversationBufferMemory 创建对话缓冲区记忆
func NewConversationBufferMemory(maxSize int) *ConversationBufferMemory {
	return &ConversationBufferMemory{
		messages: make([]core.Message, 0),
		maxSize:  maxSize,
	}
}

// AddMessage 添加消息
func (m *ConversationBufferMemory) AddMessage(message core.Message) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.messages = append(m.messages, message)

	// 如果超过最大大小，移除最旧的消息
	if len(m.messages) > m.maxSize {
		m.messages = m.messages[1:]
	}

	return nil
}

// GetMessages 获取所有消息
func (m *ConversationBufferMemory) GetMessages() []core.Message {
	m.mu.RLock()
	defer m.mu.RUnlock()

	// 返回副本以避免并发修改
	result := make([]core.Message, len(m.messages))
	copy(result, m.messages)
	return result
}

// GetMessagesByRole 根据角色获取消息
func (m *ConversationBufferMemory) GetMessagesByRole(role string) []core.Message {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var result []core.Message
	for _, msg := range m.messages {
		if msg.Role == role {
			result = append(result, msg)
		}
	}
	return result
}

// Clear 清空记忆
func (m *ConversationBufferMemory) Clear() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.messages = make([]core.Message, 0)
	return nil
}

// GetLastMessages 获取最后N条消息
func (m *ConversationBufferMemory) GetLastMessages(n int) []core.Message {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if n <= 0 || len(m.messages) == 0 {
		return []core.Message{}
	}

	start := len(m.messages) - n
	if start < 0 {
		start = 0
	}

	result := make([]core.Message, len(m.messages)-start)
	copy(result, m.messages[start:])
	return result
}

// SearchMessages 搜索消息
func (m *ConversationBufferMemory) SearchMessages(query string) []core.Message {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var result []core.Message
	queryLower := strings.ToLower(query)

	for _, msg := range m.messages {
		if strings.Contains(strings.ToLower(msg.Content), queryLower) {
			result = append(result, msg)
		}
	}
	return result
}

// ConversationSummaryMemory 对话摘要记忆
type ConversationSummaryMemory struct {
	messages []core.Message
	summary  string
	maxSize  int
	mu       sync.RWMutex
}

// NewConversationSummaryMemory 创建对话摘要记忆
func NewConversationSummaryMemory(maxSize int) *ConversationSummaryMemory {
	return &ConversationSummaryMemory{
		messages: make([]core.Message, 0),
		maxSize:  maxSize,
	}
}

// AddMessage 添加消息
func (m *ConversationSummaryMemory) AddMessage(message core.Message) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.messages = append(m.messages, message)

	// 如果超过最大大小，生成摘要并移除旧消息
	if len(m.messages) > m.maxSize {
		// 简单的摘要生成策略：保留最近的几条消息
		keepCount := m.maxSize / 2
		m.messages = m.messages[len(m.messages)-keepCount:]
	}

	return nil
}

// GetMessages 获取所有消息
func (m *ConversationSummaryMemory) GetMessages() []core.Message {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make([]core.Message, len(m.messages))
	copy(result, m.messages)
	return result
}

// GetMessagesByRole 根据角色获取消息
func (m *ConversationSummaryMemory) GetMessagesByRole(role string) []core.Message {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var result []core.Message
	for _, msg := range m.messages {
		if msg.Role == role {
			result = append(result, msg)
		}
	}
	return result
}

// Clear 清空记忆
func (m *ConversationSummaryMemory) Clear() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.messages = make([]core.Message, 0)
	m.summary = ""
	return nil
}

// GetLastMessages 获取最后N条消息
func (m *ConversationSummaryMemory) GetLastMessages(n int) []core.Message {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if n <= 0 || len(m.messages) == 0 {
		return []core.Message{}
	}

	start := len(m.messages) - n
	if start < 0 {
		start = 0
	}

	result := make([]core.Message, len(m.messages)-start)
	copy(result, m.messages[start:])
	return result
}

// SearchMessages 搜索消息
func (m *ConversationSummaryMemory) SearchMessages(query string) []core.Message {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var result []core.Message
	queryLower := strings.ToLower(query)

	for _, msg := range m.messages {
		if strings.Contains(strings.ToLower(msg.Content), queryLower) {
			result = append(result, msg)
		}
	}
	return result
}

// GetSummary 获取摘要
func (m *ConversationSummaryMemory) GetSummary() string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.summary
}

// SetSummary 设置摘要
func (m *ConversationSummaryMemory) SetSummary(summary string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.summary = summary
}

// ConversationWindowMemory 对话窗口记忆
type ConversationWindowMemory struct {
	messages   []core.Message
	windowSize int
	mu         sync.RWMutex
}

// NewConversationWindowMemory 创建对话窗口记忆
func NewConversationWindowMemory(windowSize int) *ConversationWindowMemory {
	return &ConversationWindowMemory{
		messages:   make([]core.Message, 0),
		windowSize: windowSize,
	}
}

// AddMessage 添加消息
func (m *ConversationWindowMemory) AddMessage(message core.Message) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.messages = append(m.messages, message)

	// 保持窗口大小
	if len(m.messages) > m.windowSize {
		m.messages = m.messages[1:]
	}

	return nil
}

// GetMessages 获取所有消息
func (m *ConversationWindowMemory) GetMessages() []core.Message {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make([]core.Message, len(m.messages))
	copy(result, m.messages)
	return result
}

// GetMessagesByRole 根据角色获取消息
func (m *ConversationWindowMemory) GetMessagesByRole(role string) []core.Message {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var result []core.Message
	for _, msg := range m.messages {
		if msg.Role == role {
			result = append(result, msg)
		}
	}
	return result
}

// Clear 清空记忆
func (m *ConversationWindowMemory) Clear() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.messages = make([]core.Message, 0)
	return nil
}

// GetLastMessages 获取最后N条消息
func (m *ConversationWindowMemory) GetLastMessages(n int) []core.Message {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if n <= 0 || len(m.messages) == 0 {
		return []core.Message{}
	}

	start := len(m.messages) - n
	if start < 0 {
		start = 0
	}

	result := make([]core.Message, len(m.messages)-start)
	copy(result, m.messages[start:])
	return result
}

// SearchMessages 搜索消息
func (m *ConversationWindowMemory) SearchMessages(query string) []core.Message {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var result []core.Message
	queryLower := strings.ToLower(query)

	for _, msg := range m.messages {
		if strings.Contains(strings.ToLower(msg.Content), queryLower) {
			result = append(result, msg)
		}
	}
	return result
}

// GetWindowSize 获取窗口大小
func (m *ConversationWindowMemory) GetWindowSize() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.windowSize
}

// SetWindowSize 设置窗口大小
func (m *ConversationWindowMemory) SetWindowSize(size int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.windowSize = size

	// 如果当前消息数量超过新的窗口大小，移除旧消息
	if len(m.messages) > size {
		m.messages = m.messages[len(m.messages)-size:]
	}
}

// ConversationTokenMemory 对话Token记忆
type ConversationTokenMemory struct {
	messages  []core.Message
	maxTokens int
	mu        sync.RWMutex
}

// NewConversationTokenMemory 创建对话Token记忆
func NewConversationTokenMemory(maxTokens int) *ConversationTokenMemory {
	return &ConversationTokenMemory{
		messages:  make([]core.Message, 0),
		maxTokens: maxTokens,
	}
}

// AddMessage 添加消息
func (m *ConversationTokenMemory) AddMessage(message core.Message) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.messages = append(m.messages, message)

	// 简单的token计算（按字符数估算）
	currentTokens := m.estimateTokens()
	if currentTokens > m.maxTokens {
		// 移除最旧的消息直到token数在限制内
		for currentTokens > m.maxTokens && len(m.messages) > 0 {
			m.messages = m.messages[1:]
			currentTokens = m.estimateTokens()
		}
	}

	return nil
}

// GetMessages 获取所有消息
func (m *ConversationTokenMemory) GetMessages() []core.Message {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make([]core.Message, len(m.messages))
	copy(result, m.messages)
	return result
}

// GetMessagesByRole 根据角色获取消息
func (m *ConversationTokenMemory) GetMessagesByRole(role string) []core.Message {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var result []core.Message
	for _, msg := range m.messages {
		if msg.Role == role {
			result = append(result, msg)
		}
	}
	return result
}

// Clear 清空记忆
func (m *ConversationTokenMemory) Clear() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.messages = make([]core.Message, 0)
	return nil
}

// GetLastMessages 获取最后N条消息
func (m *ConversationTokenMemory) GetLastMessages(n int) []core.Message {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if n <= 0 || len(m.messages) == 0 {
		return []core.Message{}
	}

	start := len(m.messages) - n
	if start < 0 {
		start = 0
	}

	result := make([]core.Message, len(m.messages)-start)
	copy(result, m.messages[start:])
	return result
}

// SearchMessages 搜索消息
func (m *ConversationTokenMemory) SearchMessages(query string) []core.Message {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var result []core.Message
	queryLower := strings.ToLower(query)

	for _, msg := range m.messages {
		if strings.Contains(strings.ToLower(msg.Content), queryLower) {
			result = append(result, msg)
		}
	}
	return result
}

// estimateTokens 估算token数量
func (m *ConversationTokenMemory) estimateTokens() int {
	totalChars := 0
	for _, msg := range m.messages {
		totalChars += len(msg.Content)
	}
	// 简单的估算：1个token约等于4个字符
	return totalChars / 4
}

// GetMaxTokens 获取最大token数
func (m *ConversationTokenMemory) GetMaxTokens() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.maxTokens
}

// SetMaxTokens 设置最大token数
func (m *ConversationTokenMemory) SetMaxTokens(tokens int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.maxTokens = tokens

	// 如果当前token数超过新的限制，移除旧消息
	currentTokens := m.estimateTokens()
	if currentTokens > tokens {
		for currentTokens > tokens && len(m.messages) > 0 {
			m.messages = m.messages[1:]
			currentTokens = m.estimateTokens()
		}
	}
}
