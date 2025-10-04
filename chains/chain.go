package chains

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/CZwwww/agents/core"
	"github.com/CZwwww/agents/prompts"
)

// Chain 链式处理器接口
type Chain interface {
	// Process 处理消息
	Process(ctx context.Context, messages []core.Message, tools []core.Tool) (string, error)

	// GetName 获取链名称
	GetName() string
}

// LLMChain 大语言模型链
type LLMChain struct {
	Name     string
	Prompt   prompts.PromptTemplate
	LLM      LLM
	Tools    []core.Tool
	ToolMode bool
}

// NewLLMChain 创建LLM链
func NewLLMChain(name string, prompt prompts.PromptTemplate, llm LLM, tools []core.Tool) *LLMChain {
	return &LLMChain{
		Name:     name,
		Prompt:   prompt,
		LLM:      llm,
		Tools:    tools,
		ToolMode: len(tools) > 0,
	}
}

// GetName 获取链名称
func (c *LLMChain) GetName() string {
	return c.Name
}

// Process 处理消息
func (c *LLMChain) Process(ctx context.Context, messages []core.Message, tools []core.Tool) (string, error) {
	// 检查是否是ReAct模式
	if c.isReActMode() {
		return c.processReAct(ctx, messages, tools)
	}

	// 如果有工具，使用工具模式
	if c.ToolMode && len(tools) > 0 {
		return c.processWithTools(ctx, messages, tools)
	}

	// 普通处理模式
	return c.processNormal(ctx, messages)
}

// processNormal 普通处理模式
func (c *LLMChain) processNormal(ctx context.Context, messages []core.Message) (string, error) {
	// 构建提示
	prompt := c.Prompt.Format(messages)

	// 调用LLM
	response, err := c.LLM.Generate(ctx, prompt)
	if err != nil {
		return "", fmt.Errorf("LLM生成失败: %w", err)
	}

	return response, nil
}

// processWithTools 工具模式处理
func (c *LLMChain) processWithTools(ctx context.Context, messages []core.Message, tools []core.Tool) (string, error) {
	// 构建包含工具信息的提示
	prompt := c.buildToolPrompt(messages, tools)

	// 调用LLM
	response, err := c.LLM.Generate(ctx, prompt)
	if err != nil {
		return "", fmt.Errorf("LLM生成失败: %w", err)
	}

	// 检查是否需要调用工具
	if c.needsToolCall(response) {
		toolResponse, err := c.executeTools(ctx, response, tools)
		if err != nil {
			return "", fmt.Errorf("工具执行失败: %w", err)
		}

		// 将工具响应添加到上下文中，再次调用LLM
		finalPrompt := c.buildFinalPrompt(messages, response, toolResponse)
		finalResponse, err := c.LLM.Generate(ctx, finalPrompt)
		if err != nil {
			return "", fmt.Errorf("最终LLM生成失败: %w", err)
		}

		return finalResponse, nil
	}

	return response, nil
}

// buildToolPrompt 构建包含工具信息的提示
func (c *LLMChain) buildToolPrompt(messages []core.Message, tools []core.Tool) string {
	var toolDescriptions []string
	for _, tool := range tools {
		toolDescriptions = append(toolDescriptions,
			fmt.Sprintf("- %s: %s", tool.Name(), tool.Description()))
	}

	toolSection := ""
	if len(toolDescriptions) > 0 {
		toolSection = fmt.Sprintf("\n可用工具:\n%s\n", strings.Join(toolDescriptions, "\n"))
	}

	// 将工具信息添加到系统消息
	systemMsg := fmt.Sprintf("你是一个智能助手。%s你可以使用上述工具来帮助用户。", toolSection)

	// 构建完整提示
	var allMessages []core.Message
	allMessages = append(allMessages, core.Message{Role: "system", Content: systemMsg})
	allMessages = append(allMessages, messages...)

	return c.Prompt.Format(allMessages)
}

// buildFinalPrompt 构建最终提示
func (c *LLMChain) buildFinalPrompt(messages []core.Message, llmResponse, toolResponse string) string {
	var allMessages []core.Message
	allMessages = append(allMessages, messages...)
	allMessages = append(allMessages, core.Message{Role: "assistant", Content: llmResponse})
	allMessages = append(allMessages, core.Message{Role: "system", Content: fmt.Sprintf("工具执行结果: %s", toolResponse)})

	return c.Prompt.Format(allMessages)
}

// needsToolCall 检查是否需要调用工具
func (c *LLMChain) needsToolCall(response string) bool {
	// 简单的工具调用检测
	return strings.Contains(response, "调用工具") || strings.Contains(response, "使用工具")
}

// executeTools 执行工具
func (c *LLMChain) executeTools(ctx context.Context, response string, tools []core.Tool) (string, error) {
	// 这里应该解析LLM响应中的工具调用指令
	// 为了简化，我们返回一个示例响应
	return "工具执行完成", nil
}

// isReActMode 检查是否是ReAct模式
func (c *LLMChain) isReActMode() bool {
	// 检查提示模板是否是ReAct类型
	_, ok := c.Prompt.(*prompts.ReActPromptTemplate)
	return ok
}

// processReAct 处理ReAct模式
func (c *LLMChain) processReAct(ctx context.Context, messages []core.Message, tools []core.Tool) (string, error) {
	// 构建ReAct提示
	prompt := c.Prompt.Format(messages)

	// 调用LLM生成初始响应
	response, err := c.LLM.Generate(ctx, prompt)
	if err != nil {
		return "", fmt.Errorf("LLM生成失败: %w", err)
	}

	// 执行ReAct循环
	finalAnswer, err := c.executeReActLoop(ctx, response, tools)
	if err != nil {
		return "", fmt.Errorf("ReAct循环执行失败: %w", err)
	}

	return finalAnswer, nil
}

// executeReActLoop 执行ReAct循环
func (c *LLMChain) executeReActLoop(ctx context.Context, initialResponse string, tools []core.Tool) (string, error) {
	maxIterations := 5 // 最大迭代次数
	currentResponse := initialResponse

	for i := 0; i < maxIterations; i++ {
		// 检查是否已经得到最终答案
		if c.hasFinalAnswer(currentResponse) {
			return c.extractFinalAnswer(currentResponse), nil
		}

		// 解析Action
		action, actionInput, err := parseAction(currentResponse)
		if err != nil {
			return "", fmt.Errorf("解析Action失败: %w", err)
		}

		if action == "" {
			// 没有Action，可能已经是最终答案
			return currentResponse, nil
		}

		// 执行工具
		observation, err := c.executeAction(ctx, action, actionInput, tools)
		if err != nil {
			return "", fmt.Errorf("执行工具失败: %w", err)
		}

		// 构建下一轮的提示
		nextPrompt := fmt.Sprintf("%s\nObservation: %s\n", currentResponse, observation)

		// 调用LLM继续思考
		nextResponse, err := c.LLM.Generate(ctx, nextPrompt)
		if err != nil {
			return "", fmt.Errorf("LLM继续生成失败: %w", err)
		}

		currentResponse = nextResponse
	}

	// 如果达到最大迭代次数，返回当前响应
	return currentResponse, nil
}

// hasFinalAnswer 检查是否包含最终答案
func (c *LLMChain) hasFinalAnswer(response string) bool {
	return strings.Contains(response, "Final Answer:") || strings.Contains(response, "最终答案:")
}

// extractFinalAnswer 提取最终答案
func (c *LLMChain) extractFinalAnswer(response string) string {
	// 查找Final Answer部分
	if strings.Contains(response, "Final Answer:") {
		parts := strings.Split(response, "Final Answer:")
		if len(parts) > 1 {
			return strings.TrimSpace(parts[1])
		}
	}

	if strings.Contains(response, "最终答案:") {
		parts := strings.Split(response, "最终答案:")
		if len(parts) > 1 {
			return strings.TrimSpace(parts[1])
		}
	}

	return response
}

// parseAction 解析Action和Action Input
func parseAction(response string) (action, actionInput string, err error) {
	// 正则表达式解析
	actionPattern := regexp.MustCompile(`Action:\s*(\w+)`)
	actionInputPattern := regexp.MustCompile(`Action Input:\s*(.+)`)

	actionMatch := actionPattern.FindStringSubmatch(response)
	actionInputMatch := actionInputPattern.FindStringSubmatch(response)

	if len(actionMatch) > 1 {
		action = actionMatch[1]
	}

	if len(actionInputMatch) > 1 {
		actionInput = strings.TrimSpace(actionInputMatch[1])
	}

	return action, actionInput, nil
}

// executeAction 执行Action
func (c *LLMChain) executeAction(ctx context.Context, action, actionInput string, tools []core.Tool) (string, error) {
	// 查找对应的工具
	for _, tool := range tools {
		if tool.Name() == action {
			// 解析actionInput为JSON格式的参数
			args, err := parseActionInput(actionInput)
			if err != nil {
				return "", fmt.Errorf("解析Action Input失败: %w", err)
			}

			// 执行工具
			toolInput := core.ToolInput{
				Name: action,
				Args: args,
			}
			output, err := tool.Execute(ctx, toolInput)
			if err != nil {
				return "", fmt.Errorf("工具执行失败: %w", err)
			}

			// 直接获取ToolOutput的Content
			return output.Content, nil
		}
	}

	return "", fmt.Errorf("未找到工具: %s", action)
}

// parseActionInput 解析Action Input
func parseActionInput(actionInput string) (map[string]interface{}, error) {
	// 简单的参数解析，实际应用中应该使用JSON解析
	args := make(map[string]interface{})

	// 移除引号和多余的空格
	actionInput = strings.Trim(actionInput, `"'`)

	// 简单的参数解析逻辑
	// 检查是否包含数学表达式（数字和运算符）
	if strings.ContainsAny(actionInput, "+-*/") ||
		strings.Contains(actionInput, "expression") ||
		strings.ContainsAny(actionInput, "0123456789") {
		// 计算器工具
		args["expression"] = actionInput
	} else if strings.Contains(actionInput, "city") ||
		strings.Contains(actionInput, "北京") ||
		strings.Contains(actionInput, "上海") ||
		strings.Contains(actionInput, "广州") ||
		strings.Contains(actionInput, "深圳") {
		// 天气工具
		args["city"] = actionInput
	} else {
		// 默认参数
		args["input"] = actionInput
	}

	return args, nil
}

// SequentialChain 顺序链
type SequentialChain struct {
	Name   string
	Chains []Chain
}

// NewSequentialChain 创建顺序链
func NewSequentialChain(name string, chains []Chain) *SequentialChain {
	return &SequentialChain{
		Name:   name,
		Chains: chains,
	}
}

// GetName 获取链名称
func (c *SequentialChain) GetName() string {
	return c.Name
}

// Process 顺序处理
func (c *SequentialChain) Process(ctx context.Context, messages []core.Message, tools []core.Tool) (string, error) {
	var result string
	var err error

	for _, chain := range c.Chains {
		// 为每个链创建新的消息上下文
		chainMessages := append(messages, core.Message{
			Role:    "system",
			Content: fmt.Sprintf("前一步的结果: %s", result),
		})

		result, err = chain.Process(ctx, chainMessages, tools)
		if err != nil {
			return "", fmt.Errorf("链 %s 处理失败: %w", chain.GetName(), err)
		}
	}

	return result, nil
}

// ParallelChain 并行链
type ParallelChain struct {
	Name   string
	Chains []Chain
}

// NewParallelChain 创建并行链
func NewParallelChain(name string, chains []Chain) *ParallelChain {
	return &ParallelChain{
		Name:   name,
		Chains: chains,
	}
}

// GetName 获取链名称
func (c *ParallelChain) GetName() string {
	return c.Name
}

// Process 并行处理
func (c *ParallelChain) Process(ctx context.Context, messages []core.Message, tools []core.Tool) (string, error) {
	type result struct {
		output string
		err    error
	}

	results := make(chan result, len(c.Chains))

	// 启动所有链的并行处理
	for _, chain := range c.Chains {
		go func(ch Chain) {
			output, err := ch.Process(ctx, messages, tools)
			results <- result{output: output, err: err}
		}(chain)
	}

	// 收集结果
	var outputs []string
	var errors []error

	for i := 0; i < len(c.Chains); i++ {
		res := <-results
		if res.err != nil {
			errors = append(errors, res.err)
		} else {
			outputs = append(outputs, res.output)
		}
	}

	// 如果有错误，返回第一个错误
	if len(errors) > 0 {
		return "", fmt.Errorf("并行链处理失败: %w", errors[0])
	}

	// 合并输出
	return strings.Join(outputs, "\n---\n"), nil
}

// ConditionalChain 条件链
type ConditionalChain struct {
	Name       string
	Condition  func([]core.Message) bool
	TrueChain  Chain
	FalseChain Chain
}

// NewConditionalChain 创建条件链
func NewConditionalChain(name string, condition func([]core.Message) bool, trueChain, falseChain Chain) *ConditionalChain {
	return &ConditionalChain{
		Name:       name,
		Condition:  condition,
		TrueChain:  trueChain,
		FalseChain: falseChain,
	}
}

// GetName 获取链名称
func (c *ConditionalChain) GetName() string {
	return c.Name
}

// Process 条件处理
func (c *ConditionalChain) Process(ctx context.Context, messages []core.Message, tools []core.Tool) (string, error) {
	if c.Condition(messages) {
		return c.TrueChain.Process(ctx, messages, tools)
	}
	return c.FalseChain.Process(ctx, messages, tools)
}

// LLM LLM接口（临时定义）
type LLM interface {
	Generate(ctx context.Context, prompt string) (string, error)
	GetModelName() string
	GetMaxTokens() int
	GetTemperature() float64
}
