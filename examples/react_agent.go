package examples

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/CZwwww/agents/llm"
	"github.com/CZwwww/agents/memory"
	"github.com/CZwwww/agents/prompts"
	"github.com/CZwwww/agents/tools"

	"github.com/CZwwww/agents/core"

	"github.com/CZwwww/agents/chains"
)

// ToolAdapter 工具适配器，将tools.Tool适配为core.Tool
type ToolAdapter struct {
	originalTool tools.Tool
}

// Name 获取工具名称
func (t *ToolAdapter) Name() string {
	return t.originalTool.Name()
}

// Description 获取工具描述
func (t *ToolAdapter) Description() string {
	return t.originalTool.Description()
}

// Execute 执行工具
func (t *ToolAdapter) Execute(ctx context.Context, input core.ToolInput) (core.ToolOutput, error) {
	// 转换为tools.ToolInput
	toolsInput := tools.ToolInput{
		Name:  input.Name,
		Args:  input.Args,
		Input: input.Input,
	}

	// 调用原始工具
	toolsOutput, err := t.originalTool.Execute(ctx, toolsInput)
	if err != nil {
		return core.ToolOutput{Error: err}, err
	}

	// 转换为core.ToolOutput
	return core.ToolOutput{
		Content: toolsOutput.Content,
		Data:    toolsOutput.Data,
		Error:   toolsOutput.Error,
	}, nil
}

// GetSchema 获取工具模式
func (t *ToolAdapter) GetSchema() map[string]interface{} {
	return t.originalTool.GetSchema()
}

// StarDescTool 明星描述工具示例
type StarDescTool struct {
	*tools.BaseTool
}

// NewStarDescTool 創建明星描述工具
func NewStarDescTool() *StarDescTool {
	return &StarDescTool{
		BaseTool: tools.NewBaseTool("star_desc", "查询明星资料", map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"name": map[string]interface{}{
					"type":        "string",
					"description": "明星姓名",
				},
			},
			"required": []string{"name"},
		}),
	}
}

// Execute 執行明星描述工具
func (t *StarDescTool) Execute(ctx context.Context, input tools.ToolInput) (tools.ToolOutput, error) {
	name, ok := input.Args["name"].(string)
	if !ok {
		return tools.ToolOutput{}, fmt.Errorf("缺少必需的参数 'name'")
	}

	if name == "周星驰" {
		return tools.ToolOutput{
			Content: "周星驰（Stephen Chow），汉族，1962年6月22日出生于中国香港，祖籍浙江宁波 [178]，华语影视男演员、导演、编剧、监制、制片人、出品人、主持人、一级演员、西南民族大学客座教授 [82]、中国人民大学教授 [82]。",
		}, nil
	}
	if name == "成龙" {
		return tools.ToolOutput{
			Content: "成龙（Jackie Chan），1954年4月7日出生于中国香港，华语影视男演员、电影导演、流行乐歌手、制片人、编剧，一级演员。1971年，以龙虎武师身份进入演艺圈。",
		}, nil
	}
	if name == "赵鸽" {
		return tools.ToolOutput{
			Content: "赵鸽，男，1998年出生于中国舞钢,中国鸽子精,南通炮王,本色出演过多部电影。",
		}, nil
	}

	return tools.ToolOutput{
		Content: "暂无录入",
	}, nil
}

// ReActAgent ReAct Agent示例
type ReActAgent struct {
	*core.BaseAgent
}

// NewReActAgent 创建ReAct Agent
func NewReActAgent(name string) *ReActAgent {
	// 创建记忆管理器
	memory := memory.NewConversationBufferMemory(20)

	// 创建工具
	toolsList := []tools.Tool{
		tools.NewCalculatorTool(),
		tools.NewWeatherTool(),
		NewStarDescTool(),
	}

	// 转换为core.Tool类型
	var coreTools []core.Tool
	for _, tool := range toolsList {
		// 创建适配器
		adapter := &ToolAdapter{originalTool: tool}
		coreTools = append(coreTools, adapter)
	}

	// 创建ReAct提示模板
	reactPrompt := prompts.NewReActPromptTemplate(coreTools)

	// 创建LLM
	factory := &llm.LLMFactory{}
	llmInstance := factory.CreateSimpleLLM()

	// 创建LLM链
	chain := chains.NewLLMChain("react-chain", reactPrompt, llmInstance, coreTools)

	baseAgent := core.NewBaseAgent(name, memory, coreTools, chain)

	return &ReActAgent{
		BaseAgent: baseAgent,
	}
}

// Run 重写Run方法以支持ReAct流程
func (r *ReActAgent) Run(ctx context.Context, input string) (string, error) {
	// 将用户输入添加到记忆中
	if r.Memory != nil {
		err := r.Memory.AddMessage(core.Message{
			Role:    "user",
			Content: input,
		})
		if err != nil {
			return "", fmt.Errorf("添加消息到记忆失败: %w", err)
		}
	}

	// 获取历史消息
	var messages []core.Message
	if r.Memory != nil {
		messages = r.Memory.GetMessages()
	}

	// 使用ReAct链处理
	if r.Chain != nil {
		result, err := r.processReAct(ctx, messages, r.Tools)
		if err != nil {
			return "", fmt.Errorf("ReAct处理失败: %w", err)
		}

		// 将结果添加到记忆中
		if r.Memory != nil {
			err = r.Memory.AddMessage(core.Message{
				Role:    "assistant",
				Content: result,
			})
			if err != nil {
				return "", fmt.Errorf("添加响应到记忆失败: %w", err)
			}
		}

		return result, nil
	}

	return "", fmt.Errorf("ReAct链未初始化")
}

// processReAct 处理ReAct流程
func (r *ReActAgent) processReAct(ctx context.Context, messages []core.Message, tools []core.Tool) (string, error) {
	// 获取ReAct提示模板
	reactPrompt, ok := r.Chain.(*chains.LLMChain).Prompt.(*prompts.ReActPromptTemplate)
	if !ok {
		return "", fmt.Errorf("链中未找到ReAct提示模板")
	}

	// 清空之前的步骤历史
	reactPrompt.ClearStepHistory()

	// 调用LLM生成初始响应
	llm := r.Chain.(*chains.LLMChain).LLM
	prompt := reactPrompt.Format(messages)

	response, err := llm.Generate(ctx, prompt)
	if err != nil {
		return "", fmt.Errorf("LLM生成失败: %w", err)
	}

	// 解析并执行ReAct循环
	finalAnswer, err := r.executeReActLoop(ctx, response, tools, llm, reactPrompt)
	if err != nil {
		return "", fmt.Errorf("ReAct循环执行失败: %w", err)
	}

	return finalAnswer, nil
}

// executeReActLoop 执行ReAct循环
func (r *ReActAgent) executeReActLoop(ctx context.Context, initialResponse string, tools []core.Tool, llm llm.LLM, reactPrompt *prompts.ReActPromptTemplate) (string, error) {
	// 更新prompt模板中的步骤历史
	reactPrompt.UpdateWithLLMResponse(initialResponse)

	// 检查是否已有最终答案
	if reactPrompt.HasFinalAnswer() {
		return reactPrompt.GetFinalAnswer(), nil
	}

	// 执行ReAct循环
	for reactPrompt.ShouldContinue() {
		// 解析Action
		action, actionInput, err := r.parseAction(initialResponse)
		if err != nil {
			return "", fmt.Errorf("解析Action失败: %w", err)
		}

		if action == "" {
			// 没有Action，可能已经是最终答案
			return initialResponse, nil
		}

		// 执行工具
		observation, err := r.executeAction(ctx, action, actionInput, tools)
		if err != nil {
			return "", fmt.Errorf("执行工具失败: %w", err)
		}

		// 添加观察结果到步骤历史
		reactPrompt.AddStep("observation", observation)

		// 重新格式化prompt（包含新的步骤历史）
		messages := r.Memory.GetMessages()
		updatedPrompt := reactPrompt.Format(messages)

		// 调用LLM继续思考
		nextResponse, err := llm.Generate(ctx, updatedPrompt)
		if err != nil {
			return "", fmt.Errorf("LLM继续生成失败: %w", err)
		}

		// 更新prompt模板中的步骤历史
		reactPrompt.UpdateWithLLMResponse(nextResponse)

		// 检查是否已有最终答案
		if reactPrompt.HasFinalAnswer() {
			return reactPrompt.GetFinalAnswer(), nil
		}

		initialResponse = nextResponse
	}

	// 如果达到最大迭代次数，返回当前响应
	return initialResponse, nil
}

// hasFinalAnswer 检查是否包含最终答案
func (r *ReActAgent) hasFinalAnswer(response string) bool {
	return strings.Contains(response, "Final Answer:") || strings.Contains(response, "最终答案:")
}

// extractFinalAnswer 提取最终答案
func (r *ReActAgent) extractFinalAnswer(response string) string {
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
func (r *ReActAgent) parseAction(response string) (action, actionInput string, err error) {
	// 简单的正则表达式解析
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
func (r *ReActAgent) executeAction(ctx context.Context, action, actionInput string, tools []core.Tool) (string, error) {
	// 查找对应的工具
	for _, tool := range tools {
		if tool.Name() == action {
			// 解析actionInput为JSON格式的参数
			args, err := r.parseActionInput(actionInput)
			if err != nil {
				return "", fmt.Errorf("解析Action Input失败: %w", err)
			}

			// 执行工具
			output, err := tool.Execute(ctx, core.ToolInput{
				Name: action,
				Args: args,
			})
			if err != nil {
				return "", fmt.Errorf("工具执行失败: %w", err)
			}

			return output.Content, nil
		}
	}

	return "", fmt.Errorf("未找到工具: %s", action)
}

// parseActionInput 解析Action Input
func (r *ReActAgent) parseActionInput(actionInput string) (map[string]interface{}, error) {
	var args map[string]interface{}
	if err := json.Unmarshal([]byte(actionInput), &args); err != nil {
		return nil, fmt.Errorf("解析Action Input失败: %w", err)
	}

	return args, nil
}
