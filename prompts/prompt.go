package prompts

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/CZwwww/agents/core"
)

// PromptTemplate 提示模板接口
type PromptTemplate interface {
	// Format 格式化提示
	Format(messages []core.Message) string

	// GetTemplate 获取模板字符串
	GetTemplate() string

	// SetTemplate 设置模板字符串
	SetTemplate(template string) error
}

// StringPromptTemplate 字符串提示模板
type StringPromptTemplate struct {
	template string
}

// NewStringPromptTemplate 创建字符串提示模板
func NewStringPromptTemplate(template string) *StringPromptTemplate {
	return &StringPromptTemplate{
		template: template,
	}
}

// GetTemplate 获取模板字符串
func (t *StringPromptTemplate) GetTemplate() string {
	return t.template
}

// SetTemplate 设置模板字符串
func (t *StringPromptTemplate) SetTemplate(template string) error {
	t.template = template
	return nil
}

// Format 格式化提示
func (t *StringPromptTemplate) Format(messages []core.Message) string {
	if t.template == "" {
		return t.formatMessages(messages)
	}

	// 查找模板中的变量占位符
	re := regexp.MustCompile(`\{(\w+)\}`)
	matches := re.FindAllStringSubmatch(t.template, -1)

	result := t.template
	for _, match := range matches {
		placeholder := match[0] // {variable}
		variable := match[1]    // variable

		var replacement string
		switch variable {
		case "messages":
			replacement = t.formatMessages(messages)
		case "conversation":
			replacement = t.formatConversation(messages)
		case "history":
			replacement = t.formatHistory(messages)
		default:
			replacement = fmt.Sprintf("[%s]", variable)
		}

		result = strings.ReplaceAll(result, placeholder, replacement)
	}

	return result
}

// formatMessages 格式化消息
func (t *StringPromptTemplate) formatMessages(messages []core.Message) string {
	var parts []string

	for _, msg := range messages {
		switch msg.Role {
		case "system":
			parts = append(parts, fmt.Sprintf("系统: %s", msg.Content))
		case "user":
			parts = append(parts, fmt.Sprintf("用户: %s", msg.Content))
		case "assistant":
			parts = append(parts, fmt.Sprintf("助手: %s", msg.Content))
		default:
			parts = append(parts, fmt.Sprintf("%s: %s", msg.Role, msg.Content))
		}
	}

	return strings.Join(parts, "\n")
}

// formatConversation 格式化对话
func (t *StringPromptTemplate) formatConversation(messages []core.Message) string {
	return t.formatMessages(messages)
}

// formatHistory 格式化历史
func (t *StringPromptTemplate) formatHistory(messages []core.Message) string {
	return t.formatMessages(messages)
}

// ChatPromptTemplate 聊天提示模板
type ChatPromptTemplate struct {
	systemMessage    string
	humanMessage     string
	assistantMessage string
}

// NewChatPromptTemplate 创建聊天提示模板
func NewChatPromptTemplate(system, human, assistant string) *ChatPromptTemplate {
	return &ChatPromptTemplate{
		systemMessage:    system,
		humanMessage:     human,
		assistantMessage: assistant,
	}
}

// GetTemplate 获取模板字符串
func (t *ChatPromptTemplate) GetTemplate() string {
	return fmt.Sprintf("System: %s\nHuman: %s\nAssistant: %s",
		t.systemMessage, t.humanMessage, t.assistantMessage)
}

// SetTemplate 设置模板字符串
func (t *ChatPromptTemplate) SetTemplate(template string) error {
	// 解析模板字符串并设置各个部分
	// 这里简化实现
	t.systemMessage = template
	return nil
}

// Format 格式化聊天提示
func (t *ChatPromptTemplate) Format(messages []core.Message) string {
	var parts []string

	// 添加系统消息
	if t.systemMessage != "" {
		parts = append(parts, fmt.Sprintf("系统: %s", t.systemMessage))
	}

	// 添加对话历史
	for _, msg := range messages {
		switch msg.Role {
		case "user":
			if t.humanMessage != "" {
				formatted := strings.ReplaceAll(t.humanMessage, "{input}", msg.Content)
				parts = append(parts, formatted)
			} else {
				parts = append(parts, fmt.Sprintf("用户: %s", msg.Content))
			}
		case "assistant":
			if t.assistantMessage != "" {
				formatted := strings.ReplaceAll(t.assistantMessage, "{output}", msg.Content)
				parts = append(parts, formatted)
			} else {
				parts = append(parts, fmt.Sprintf("助手: %s", msg.Content))
			}
		case "system":
			parts = append(parts, fmt.Sprintf("系统: %s", msg.Content))
		}
	}

	return strings.Join(parts, "\n")
}

// FewShotPromptTemplate 少样本提示模板
type FewShotPromptTemplate struct {
	prefix      string
	suffix      string
	examples    []map[string]string
	inputKey    string
	outputKey   string
	separator   string
	templateStr string
}

// NewFewShotPromptTemplate 创建少样本提示模板
func NewFewShotPromptTemplate(prefix, suffix string, examples []map[string]string,
	inputKey, outputKey, separator, template string) *FewShotPromptTemplate {
	return &FewShotPromptTemplate{
		prefix:      prefix,
		suffix:      suffix,
		examples:    examples,
		inputKey:    inputKey,
		outputKey:   outputKey,
		separator:   separator,
		templateStr: template,
	}
}

// GetTemplate 获取模板字符串
func (t *FewShotPromptTemplate) GetTemplate() string {
	return fmt.Sprintf("%s\n%s\n%s", t.prefix, t.formatExamples(), t.suffix)
}

// SetTemplate 设置模板字符串
func (t *FewShotPromptTemplate) SetTemplate(template string) error {
	t.templateStr = template
	return nil
}

// Format 格式化少样本提示
func (t *FewShotPromptTemplate) Format(messages []core.Message) string {
	// 获取最后一个用户消息作为输入
	var input string
	for i := len(messages) - 1; i >= 0; i-- {
		if messages[i].Role == "user" {
			input = messages[i].Content
			break
		}
	}

	// 格式化示例
	examplesStr := t.formatExamples()

	// 构建最终提示
	result := t.prefix
	if examplesStr != "" {
		result += "\n" + examplesStr
	}
	result += "\n" + t.suffix

	// 替换输入占位符
	result = strings.ReplaceAll(result, "{input}", input)

	return result
}

// formatExamples 格式化示例
func (t *FewShotPromptTemplate) formatExamples() string {
	var parts []string

	for _, example := range t.examples {
		input := example[t.inputKey]
		output := example[t.outputKey]

		if t.templateStr != "" {
			formatted := strings.ReplaceAll(t.templateStr, "{input}", input)
			formatted = strings.ReplaceAll(formatted, "{output}", output)
			parts = append(parts, formatted)
		} else {
			parts = append(parts, fmt.Sprintf("输入: %s\n输出: %s", input, output))
		}
	}

	return strings.Join(parts, "\n"+t.separator+"\n")
}

// PromptTemplateBuilder 提示模板构建器
type PromptTemplateBuilder struct {
	template  string
	variables map[string]interface{}
}

// NewPromptTemplateBuilder 创建提示模板构建器
func NewPromptTemplateBuilder() *PromptTemplateBuilder {
	return &PromptTemplateBuilder{
		variables: make(map[string]interface{}),
	}
}

// Template 设置模板
func (b *PromptTemplateBuilder) Template(template string) *PromptTemplateBuilder {
	b.template = template
	return b
}

// Variable 添加变量
func (b *PromptTemplateBuilder) Variable(name string, value interface{}) *PromptTemplateBuilder {
	b.variables[name] = value
	return b
}

// Build 构建模板
func (b *PromptTemplateBuilder) Build() PromptTemplate {
	template := &StringPromptTemplate{template: b.template}
	return template
}

// ReActStep 表示ReAct过程中的一个步骤
type ReActStep struct {
	Type      string // "thought", "action", "observation", "final_answer"
	Content   string
	Timestamp int64
}

// ReActPromptTemplate ReAct提示模板
type ReActPromptTemplate struct {
	*StringPromptTemplate
	tools        []core.Tool
	stepHistory  []ReActStep
	maxSteps     int
	baseTemplate string
}

// NewReActPromptTemplate 创建ReAct提示模板
func NewReActPromptTemplate(tools []core.Tool) *ReActPromptTemplate {
	template := `你是一个智能助手，能够通过思考、行动和观察来解决问题。

你可以使用以下工具：
{tools}

请按照以下格式进行思考：
Thought: 我需要思考什么？
Action: 我应该使用哪个工具？
Action Input: 工具的输入参数是什么？
Observation: 工具执行的结果是什么？
... (这个思考/行动/观察过程可以重复多次)
Thought: 我现在知道最终答案了
Final Answer: 最终答案

{conversation}

{step_history}

现在开始思考并行动：`

	return &ReActPromptTemplate{
		StringPromptTemplate: NewStringPromptTemplate(template),
		tools:                tools,
		stepHistory:          make([]ReActStep, 0),
		maxSteps:             10,
		baseTemplate:         template,
	}
}

// AddStep 添加ReAct步骤到历史中
func (r *ReActPromptTemplate) AddStep(stepType, content string) {
	step := ReActStep{
		Type:      stepType,
		Content:   content,
		Timestamp: time.Now().Unix(),
	}
	r.stepHistory = append(r.stepHistory, step)
}

// GetStepHistory 获取步骤历史
func (r *ReActPromptTemplate) GetStepHistory() []ReActStep {
	return r.stepHistory
}

// ClearStepHistory 清空步骤历史
func (r *ReActPromptTemplate) ClearStepHistory() {
	r.stepHistory = make([]ReActStep, 0)
}

// SetMaxSteps 设置最大步骤数
func (r *ReActPromptTemplate) SetMaxSteps(maxSteps int) {
	r.maxSteps = maxSteps
}

// GetMaxSteps 获取最大步骤数
func (r *ReActPromptTemplate) GetMaxSteps() int {
	return r.maxSteps
}

// ShouldContinue 检查是否应该继续ReAct循环
func (r *ReActPromptTemplate) ShouldContinue() bool {
	return len(r.stepHistory) < r.maxSteps
}

// Format 格式化ReAct提示
func (r *ReActPromptTemplate) Format(messages []core.Message) string {
	// 构建工具描述
	var toolDescriptions []string
	for _, tool := range r.tools {
		schema := tool.GetSchema()
		properties := ""
		if props, ok := schema["properties"].(map[string]interface{}); ok {
			for paramName, paramInfo := range props {
				if paramMap, ok := paramInfo.(map[string]interface{}); ok {
					if desc, ok := paramMap["description"].(string); ok {
						properties += fmt.Sprintf("  %s: %s\n", paramName, desc)
					}
				}
			}
		}

		toolDesc := fmt.Sprintf("- %s: %s", tool.Name(), tool.Description())
		if properties != "" {
			toolDesc += fmt.Sprintf("\n  参数:\n%s", strings.TrimSpace(properties))
		}
		toolDescriptions = append(toolDescriptions, toolDesc)
	}

	toolsSection := strings.Join(toolDescriptions, "\n")

	// 格式化对话历史
	var conversationParts []string
	for _, msg := range messages {
		switch msg.Role {
		case "user":
			conversationParts = append(conversationParts, fmt.Sprintf("用户: %s", msg.Content))
		case "assistant":
			conversationParts = append(conversationParts, fmt.Sprintf("助手: %s", msg.Content))
		case "system":
			conversationParts = append(conversationParts, fmt.Sprintf("系统: %s", msg.Content))
		}
	}

	conversation := strings.Join(conversationParts, "\n")

	// 构建步骤历史
	stepHistorySection := r.buildStepHistory()

	// 替换模板变量
	result := r.baseTemplate
	result = strings.ReplaceAll(result, "{tools}", toolsSection)
	result = strings.ReplaceAll(result, "{conversation}", conversation)
	result = strings.ReplaceAll(result, "{step_history}", stepHistorySection)

	// 更新内部模板
	r.template = result

	return result
}

// buildStepHistory 构建步骤历史部分
func (r *ReActPromptTemplate) buildStepHistory() string {
	if len(r.stepHistory) == 0 {
		return ""
	}

	var stepParts []string
	for _, step := range r.stepHistory {
		switch step.Type {
		case "thought":
			stepParts = append(stepParts, fmt.Sprintf("Thought: %s", step.Content))
		case "action":
			stepParts = append(stepParts, fmt.Sprintf("Action: %s", step.Content))
		case "observation":
			stepParts = append(stepParts, fmt.Sprintf("Observation: %s", step.Content))
		case "final_answer":
			stepParts = append(stepParts, fmt.Sprintf("Final Answer: %s", step.Content))
		default:
			stepParts = append(stepParts, fmt.Sprintf("%s: %s", step.Type, step.Content))
		}
	}

	return strings.Join(stepParts, "\n")
}

// UpdateWithLLMResponse 根据LLM响应更新prompt
func (r *ReActPromptTemplate) UpdateWithLLMResponse(response string) {
	// 解析LLM响应中的步骤
	lines := strings.Split(response, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		// 解析不同类型的步骤
		if strings.HasPrefix(line, "Thought:") {
			content := strings.TrimSpace(strings.TrimPrefix(line, "Thought:"))
			r.AddStep("thought", content)
		} else if strings.HasPrefix(line, "Action:") {
			content := strings.TrimSpace(strings.TrimPrefix(line, "Action:"))
			r.AddStep("action", content)
		} else if strings.HasPrefix(line, "Action Input:") {
			content := strings.TrimSpace(strings.TrimPrefix(line, "Action Input:"))
			r.AddStep("action_input", content)
		} else if strings.HasPrefix(line, "Observation:") {
			content := strings.TrimSpace(strings.TrimPrefix(line, "Observation:"))
			r.AddStep("observation", content)
		} else if strings.HasPrefix(line, "Final Answer:") {
			content := strings.TrimSpace(strings.TrimPrefix(line, "Final Answer:"))
			r.AddStep("final_answer", content)
		}
	}
}

// HasFinalAnswer 检查是否已有最终答案
func (r *ReActPromptTemplate) HasFinalAnswer() bool {
	for _, step := range r.stepHistory {
		if step.Type == "final_answer" {
			return true
		}
	}
	return false
}

// GetFinalAnswer 获取最终答案
func (r *ReActPromptTemplate) GetFinalAnswer() string {
	for _, step := range r.stepHistory {
		if step.Type == "final_answer" {
			return step.Content
		}
	}
	return ""
}

// 预定义的提示模板
var (
	// DefaultPromptTemplate 默认提示模板
	DefaultPromptTemplate = NewStringPromptTemplate(`你是一个有用的AI助手。请根据以下对话历史回答用户的问题：

{conversation}

请提供有帮助的回答。`)

	// ToolPromptTemplate 工具提示模板
	ToolPromptTemplate = NewStringPromptTemplate(`你是一个智能助手，可以使用以下工具来帮助用户：

{conversation}

请根据用户的需求，选择合适的工具来完成任务。`)

	// ConversationPromptTemplate 对话提示模板
	ConversationPromptTemplate = NewChatPromptTemplate(
		"你是一个友好的AI助手。",
		"{input}",
		"",
	)
)
