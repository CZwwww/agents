# Go Agent Framework

一个用Go语言开发的类似LangChain的Agent框架，提供了完整的Agent系统，包括工具调用、记忆管理、链式处理和提示模板等功能。

## 特性

- 🤖 **多种Agent类型**: 聊天Agent、数学Agent、天气Agent、ReAct Agent等
- 🛠️ **工具系统**: 可扩展的工具接口和工具管理器
- 🧠 **记忆管理**: 多种记忆类型（缓冲区、窗口、摘要）
- 🔗 **链式处理**: 顺序链、并行链、条件链
- 📝 **提示模板**: 灵活的提示模板系统，支持ReAct模式
- 🔄 **LLM集成**: 支持多种LLM接口
- 🧪 **完整测试**: 包含单元测试和集成测试

## 项目结构

```
agents/
├── agents/           # 核心包
│   ├── agent.go      # Agent核心接口和基础实现
│   ├── tool.go       # 工具系统
│   ├── memory.go     # 记忆管理系统
│   ├── chain.go      # 链式处理系统
│   ├── prompt.go     # 提示模板系统
│   ├── llm.go        # LLM接口和实现
│   ├── examples.go   # 示例Agent实现
│   └── *_test.go     # 测试文件
├── cmd/
│   └── main.go       # 演示程序
├── go.mod            # Go模块文件
└── README.md         # 项目文档
```

## 快速开始

### 1. 安装依赖

```bash
go mod tidy
```

### 2. 运行演示

```bash
go run cmd/main.go
```

### 3. 运行测试

```bash
go test ./...
```

## 核心组件

### Agent接口

Agent是框架的核心，定义了智能助手的基本行为：

```go
type Agent interface {
    Run(ctx context.Context, input string) (string, error)
    GetMemory() Memory
    GetTools() []Tool
    GetName() string
}
```

### 工具系统

工具允许Agent执行特定任务：

```go
type Tool interface {
    Name() string
    Description() string
    Execute(ctx context.Context, input ToolInput) (ToolOutput, error)
    GetSchema() map[string]interface{}
}
```

示例工具：
- `CalculatorTool`: 数学计算
- `WeatherTool`: 天气查询

### 记忆管理

提供多种记忆类型来管理对话历史：

```go
type Memory interface {
    AddMessage(message Message) error
    GetMessages() []Message
    GetMessagesByRole(role string) []Message
    Clear() error
}
```

支持的记忆类型：
- `ConversationBufferMemory`: 对话缓冲区记忆
- `ConversationWindowMemory`: 对话窗口记忆
- `ConversationSummaryMemory`: 对话摘要记忆

### 链式处理

链式处理允许组合多个处理步骤：

```go
type Chain interface {
    Process(ctx context.Context, messages []Message, tools []Tool) (string, error)
    GetName() string
}
```

支持的链类型：
- `LLMChain`: 大语言模型链
- `SequentialChain`: 顺序链
- `ParallelChain`: 并行链
- `ConditionalChain`: 条件链

### 提示模板

灵活的提示模板系统：

```go
type PromptTemplate interface {
    Format(messages []Message) string
    GetTemplate() string
    SetTemplate(template string) error
}
```

支持的模板类型：
- `StringPromptTemplate`: 字符串模板
- `ChatPromptTemplate`: 聊天模板
- `FewShotPromptTemplate`: 少样本模板

## 使用示例

### 创建简单的聊天Agent

```go
import "agents/agents"

// 创建记忆管理器
memory := agents.NewConversationBufferMemory(10)

// 创建工具
tools := []agents.Tool{
    agents.NewCalculatorTool(),
    agents.NewWeatherTool(),
}

// 创建LLM链
factory := &agents.LLMFactory{}
chain := factory.CreateLLMChain("chat-chain", agents.LLMChainConfig{
    LLMConfig: agents.LLMConfig{
        ModelName: "mock",
    },
    Tools: tools,
})

// 创建Agent
agent := agents.NewBaseAgent("chat-agent", memory, tools, chain)

// 运行Agent
ctx := context.Background()
response, err := agent.Run(ctx, "你好，请帮我计算2+2")
if err != nil {
    log.Fatal(err)
}
fmt.Println(response)
```

### 使用预定义的Agent

```go
import "agents/agents"

// 创建Agent管理器
manager := agents.CreateDefaultAgents()

// 运行聊天Agent
response, err := manager.RunAgent(ctx, "聊天助手", "你好")

// 运行数学Agent
response, err := manager.RunAgent(ctx, "数学助手", "计算5*3")

// 运行天气Agent
response, err := manager.RunAgent(ctx, "天气助手", "北京天气如何？")

// 运行ReAct Agent
response, err := manager.RunAgent(ctx, "ReAct助手", "请计算2+3的结果，然后查询北京的天气")
```

### 创建自定义工具

```go
type CustomTool struct {
    *agents.BaseTool
}

func NewCustomTool() *CustomTool {
    schema := map[string]interface{}{
        "type": "object",
        "properties": map[string]interface{}{
            "param": map[string]interface{}{
                "type":        "string",
                "description": "参数描述",
            },
        },
        "required": []string{"param"},
    }

    return &CustomTool{
        BaseTool: agents.NewBaseTool("custom", "自定义工具", schema),
    }
}

func (t *CustomTool) Execute(ctx context.Context, input agents.ToolInput) (agents.ToolOutput, error) {
    param := input.Args["param"].(string)
    
    // 实现工具逻辑
    result := fmt.Sprintf("处理参数: %s", param)
    
	return agents.ToolOutput{
		Content: result,
		Data: map[string]interface{}{
			"param": param,
			"result": result,
		},
	}, nil
}
```

### 使用ReAct Agent

```go
import "agents/agents"

// 创建ReAct Agent
reactAgent := agents.NewReActAgent("my-react-agent")

// 运行复杂任务
ctx := context.Background()
response, err := reactAgent.Run(ctx, "请计算10*5的结果，然后查询上海的天气，最后告诉我两个结果")

// ReAct Agent会自动：
// 1. 思考需要计算10*5
// 2. 使用calculator工具计算
// 3. 观察计算结果
// 4. 思考需要查询上海天气
// 5. 使用weather工具查询
// 6. 观察天气结果
// 7. 思考并给出最终答案

if err != nil {
    log.Fatal(err)
}
fmt.Println(response)

// 高级用法：自定义ReAct提示模板
tools := []agents.Tool{
    agents.NewCalculatorTool(),
    agents.NewWeatherTool(),
}

// 创建ReAct提示模板
reactPrompt := agents.NewReActPromptTemplate(tools)

// 设置最大步骤数
reactPrompt.SetMaxSteps(8)

// 手动添加步骤（可选）
reactPrompt.AddStep("thought", "开始分析用户需求")

// 创建自定义ReAct Agent
customAgent := &agents.ReActAgent{
    BaseAgent: agents.NewBaseAgent("custom-react", memory, tools, chain),
}
```

## Agent类型

### 聊天Agent
通用对话Agent，支持多轮对话和工具调用。

### 数学Agent
专门处理数学问题的Agent，内置计算器工具。

### 天气Agent
专门查询天气信息的Agent，内置天气工具。

### 多步骤Agent
支持多步骤任务处理的Agent，使用顺序链执行复杂任务。

### 条件Agent
根据用户输入条件选择不同处理链的Agent。

### ReAct Agent
基于ReAct（Reasoning and Acting）模式的智能Agent，能够通过思考、行动和观察的循环来解决问题。ReAct Agent会：
1. **思考（Thought）**: 分析当前情况和需要采取的行动
2. **行动（Action）**: 选择合适的工具并执行
3. **观察（Observation）**: 分析工具执行结果
4. **重复**: 根据观察结果继续思考，直到得出最终答案

**动态Prompt更新**: ReAct Agent支持将大模型的思考过程动态更新到prompt中，实现真正的ReAct循环。每次LLM响应后，系统会：
- 解析响应中的Thought、Action、Observation等步骤
- 将步骤添加到prompt模板的历史中
- 在下一轮调用时包含完整的思考历史
- 支持最大步骤数限制，防止无限循环

## 扩展指南

### 添加新的LLM实现

```go
type CustomLLM struct {
    *agents.BaseLLM
}

func (l *CustomLLM) Generate(ctx context.Context, prompt string) (string, error) {
    // 实现自定义LLM逻辑
    return "自定义LLM响应", nil
}
```

### 添加新的记忆类型

```go
type CustomMemory struct {
    // 自定义记忆实现
}

func (m *CustomMemory) AddMessage(message agents.Message) error {
    // 实现自定义记忆逻辑
    return nil
}
```

### 添加新的链类型

```go
type CustomChain struct {
    name string
}

func (c *CustomChain) Process(ctx context.Context, messages []agents.Message, tools []agents.Tool) (string, error) {
    // 实现自定义链逻辑
    return "自定义链响应", nil
}
```

## 测试

运行所有测试：

```bash
go test ./...
```

运行特定包的测试：

```bash
go test ./agent_test.go
go test ./memory_test.go
go test ./tool_test.go
```

## 贡献

欢迎贡献代码！请遵循以下步骤：

1. Fork项目
2. 创建特性分支
3. 提交更改
4. 推送到分支
5. 创建Pull Request

## 许可证

MIT License

## 未来计划

- [ ] 支持更多LLM提供商
- [ ] 添加向量数据库支持
- [ ] 实现Agent之间的通信
- [ ] 添加可视化界面
- [ ] 支持插件系统
- [ ] 添加性能监控
- [ ] 支持分布式部署

## 参考

本框架受到以下项目启发：
- [LangChain](https://github.com/langchain-ai/langchain)
- [AutoGPT](https://github.com/Significant-Gravitas/AutoGPT)
- [LangGraph](https://github.com/langchain-ai/langgraph)
