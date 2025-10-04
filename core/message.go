package core

// Message 表示对话中的一条消息
type Message struct {
	Role    string `json:"role"` // "user", "assistant", "system"
	Content string `json:"content"`
	Name    string `json:"name,omitempty"`
}
