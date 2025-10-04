# 🤖 Go Agent Framework

一个用Go语言开发的智能Agent框架，提供了完整的Agent系统，包括工具调用、记忆管理、链式处理和ReAct推理模式等功能。该项目受到LangChain启发，旨在为Go开发者提供强大而易用的AI Agent开发工具。

## ✨ 核心特性

- 🧠 **智能Agent系统**: 支持多种Agent类型，包括聊天、数学、天气、ReAct等
- 🛠️ **可扩展工具系统**: 内置计算器、天气查询等工具，支持自定义工具开发
- 💾 **多种记忆管理**: 缓冲区记忆、窗口记忆、摘要记忆等多种记忆类型
- 🔗 **链式处理架构**: 顺序链、并行链、条件链等灵活的处理方式
- 🎯 **ReAct推理模式**: 基于思考-行动-观察循环的智能推理
- 📝 **灵活提示模板**: 支持字符串模板、聊天模板、ReAct模板等
- 🔄 **LLM集成**: 支持多种大语言模型接口
- 🧪 **完整测试覆盖**: 包含单元测试和集成测试
- 🚀 **终端交互界面**: 提供友好的命令行交互体验

## 📁 项目结构

```
agents/
├── cmd/                    # 主程序入口
│   └── main.go            # 终端交互程序
├── core/                  # 核心接口定义
│   ├── agent.go          # Agent核心接口和基础实现
│   ├── interfaces.go     # 核心接口定义
│   └── message.go        # 消息结构定义
├── examples/             # 示例实现
│   └── react_agent.go    # ReAct Agent示例
├── chains/               # 链式处理系统
│   ├── chain.go         # 链式处理器实现
│   ├── chain_factory.go # 链工厂
│   └── llm_adapter.go   # LLM适配器
├── tools/               # 工具系统
│   └── tool.go         # 工具接口和实现
├── memory/             # 记忆管理系统
│   └── memory.go       # 记忆管理实现
├── llm/                # 大语言模型
│   └── llm.go          # LLM接口和实现
├── prompts/            # 提示模板系统
│   └── prompt.go       # 提示模板实现
├── logger/             # 日志系统
│   ├── logger.go       # 日志实现
│   └── config.go       # 日志配置
├── tests/              # 测试文件
│   └── agent_test.go   # Agent测试
├── go.mod              # Go模块文件
└── README.md           # 项目文档
```

## 🚀 快速开始

### 1. 环境要求

- Go 1.25.1 或更高版本
- Git

### 2. 安装和运行

```bash
# 克隆项目
git clone <repository-url>
cd agents

# 安装依赖
go mod tidy

# 运行终端交互程序
go run cmd/main.go
```

### 3. 运行测试

```bash
# 运行所有测试
go test ./...

# 运行特定包的测试
go test ./core
go test ./tools
go test ./memory
```

## 🎯 使用示例

### 基本使用

运行程序后，您将看到一个友好的终端界面：

```
🤖 Go Agent 終端對話助手
=====================================
輸入 'exit' 或 'quit' 退出
輸入 'help' 查看幫助信息
輸入 'clear' 清空屏幕
=====================================

👤 您: 你好，请帮我计算2+3
🤖 AI助手: 我来帮您计算2+3的结果。

Action: calculator
Action Input: {"expression": "2+3"}

Observation: 2+3 = 5

Final Answer: 2+3的结果是5。
```

### 可用命令

- `help` - 显示帮助信息
- `clear` - 清空屏幕
- `status` - 显示Agent状态
- `history` - 显示对话历史
- `reset` - 重置Agent对话历史
- `tools` - 显示可用工具
- `exit` - 退出程序

## 🏗️ 核心组件详解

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

工具允许Agent执行特定任务，框架内置了多种实用工具：

```go
type Tool interface {
    Name() string
    Description() string
    Execute(ctx context.Context, input ToolInput) (ToolOutput, error)
    GetSchema() map[string]interface{}
}
```

**内置工具：**
- `CalculatorTool`: 数学计算工具，支持四则运算和括号
- `WeatherTool`: 天气查询工具，支持多个城市查询
- `StarDescTool`: 明星资料查询工具（示例）

### 记忆管理

提供多种记忆类型来管理对话历史：

```go
type Memory interface {
    AddMessage(message Message) error
    GetMessages() []Message
    GetMessagesByRole(role string) []Message
    Clear() error
    GetLastMessages(n int) []Message
    SearchMessages(query string) []Message
}
```

**支持的记忆类型：**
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

**支持的链类型：**
- `LLMChain`: 大语言模型链
- `SequentialChain`: 顺序链
- `ParallelChain`: 并行链
- `ConditionalChain`: 条件链

### ReAct推理模式

ReAct（Reasoning and Acting）是一种先进的推理模式，Agent通过以下循环来解决问题：

1. **思考（Thought）**: 分析当前情况和需要采取的行动
2. **行动（Action）**: 选择合适的工具并执行
3. **观察（Observation）**: 分析工具执行结果
4. **重复**: 根据观察结果继续思考，直到得出最终答案

## 💻 开发指南

### 创建自定义工具

```go
type CustomTool struct {
    *tools.BaseTool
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
        BaseTool: tools.NewBaseTool("custom", "自定义工具", schema),
    }
}

func (t *CustomTool) Execute(ctx context.Context, input tools.ToolInput) (tools.ToolOutput, error) {
    param := input.Args["param"].(string)
    
    // 实现工具逻辑
    result := fmt.Sprintf("处理参数: %s", param)
    
    return tools.ToolOutput{
        Content: result,
        Data: map[string]interface{}{
            "param": param,
            "result": result,
        },
    }, nil
}
```

### 创建自定义Agent

```go
func NewCustomAgent(name string) *core.BaseAgent {
    // 创建记忆管理器
    memory := memory.NewConversationBufferMemory(20)

    // 创建工具
    tools := []core.Tool{
        tools.NewCalculatorTool(),
        tools.NewWeatherTool(),
    }

    // 创建LLM
    factory := &llm.LLMFactory{}
    llmInstance := factory.CreateSimpleLLM()

    // 创建链
    chain := chains.NewLLMChain("custom-chain", prompt, llmInstance, tools)

    return core.NewBaseAgent(name, memory, tools, chain)
}
```

### 扩展LLM支持

```go
type CustomLLM struct {
    *llm.BaseLLM
}

func (l *CustomLLM) Generate(ctx context.Context, prompt string) (string, error) {
    // 实现自定义LLM逻辑
    return "自定义LLM响应", nil
}
```

## 🧪 测试

项目包含完整的测试套件：

```bash
# 运行所有测试
go test ./...

# 运行特定包的测试
go test ./core -v
go test ./tools -v
go test ./memory -v

# 运行测试并显示覆盖率
go test ./... -cover
```

## 📊 性能特性

- **并发安全**: 使用sync.RWMutex保护共享状态
- **内存管理**: 支持最大消息数量限制，防止内存泄漏
- **错误处理**: 完善的错误处理和恢复机制
- **可扩展性**: 模块化设计，易于扩展新功能

## 🔧 配置选项

### 日志配置

```go
// 设置日志级别
logger.CommonConfigInstance.LogLevel = logger.LogLevelDebug

// 配置日志输出
logger.CommonConfigInstance.Output = logger.OutputConsole
```

### 记忆配置

```go
// 创建不同大小的记忆缓冲区
memory := memory.NewConversationBufferMemory(50) // 最多保存50条消息
```

## 🤝 贡献指南

我们欢迎社区贡献！请遵循以下步骤：

1. **Fork项目** - 点击右上角的Fork按钮
2. **创建分支** - `git checkout -b feature/amazing-feature`
3. **提交更改** - `git commit -m 'Add amazing feature'`
4. **推送分支** - `git push origin feature/amazing-feature`
5. **创建PR** - 在GitHub上创建Pull Request

### 开发规范

- 遵循Go语言标准格式
- 添加适当的注释和文档
- 为新功能编写测试
- 确保所有测试通过

## 📄 许可证

本项目采用 MIT 许可证 - 查看 [LICENSE](LICENSE) 文件了解详情。

## 🗺️ 路线图

### 即将推出
- [ ] 支持更多LLM提供商（OpenAI、Claude等）
- [ ] 添加向量数据库支持
- [ ] 实现Agent之间的通信
- [ ] 添加Web界面
- [ ] 支持插件系统

### 长期计划
- [ ] 分布式Agent部署
- [ ] 性能监控和指标
- [ ] 多语言支持
- [ ] 云端部署支持

## 🙏 致谢

本项目受到以下优秀项目的启发：
- [LangChain](https://github.com/langchain-ai/langchain) - Python AI应用开发框架
- [AutoGPT](https://github.com/Significant-Gravitas/AutoGPT) - 自主AI Agent
- [LangGraph](https://github.com/langchain-ai/langgraph) - 多Agent工作流

## 📞 支持

如果您遇到问题或有建议，请：

1. 查看 [Issues](https://github.com/your-repo/issues) 页面
2. 创建新的Issue描述问题
3. 参与讨论和贡献代码

---

**让AI Agent开发变得简单而强大！** 🚀