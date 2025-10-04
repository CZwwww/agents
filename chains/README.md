# Chains 链式处理器

Chains 包提供了一套强大的链式处理框架，用于构建复杂的对话流和任务处理链。

## 功能特性

- **LLMChain**: 基础的大语言模型链，支持工具调用和 ReAct 模式
- **SequentialChain**: 顺序链，按顺序执行多个子链
- **ParallelChain**: 并行链，同时执行多个子链
- **ConditionalChain**: 分支链，根据条件选择不同的执行路径
- **ChainFactory**: 链工厂，简化链的创建和管理

## 核心组件

### 1. Chain 接口

所有链都实现了 `Chain` 接口：

```go
type Chain interface {
    Process(ctx context.Context, messages []core.Message, tools []_tools.Tool) (string, error)
    GetName() string
}
```

### 2. LLMChain

LLMChain 是与 LLM 交互的核心组件，支持多种处理模式：

```go
// 基础使用
chain := NewLLMChain(
    "my-chain", 
    prompt, 
    llm, 
    tools,
)

// ReAct 模式（自动识别）
reactPrompt := prompts.NewReActPromptTemplate(tools)
reactChain := NewLLMChain("react-chain", reactPrompt, llm, tools)
```

### 3. 组合链

#### SequentialChain（顺序链）

按顺序执行多个子链：

```go
sequentialChain := NewSequentialChain("sequence", []Chain{
    analysisChain,
    summarizeChain,
})
```

#### ParallelChain（并行链）

同时执行多个子链：

```go
parallelChain := NewParallelChain("parallel", []Chain{
    sentimentChain,
    keywordChain,
})
```

#### ConditionalChain（条件链）

根据条件选择执行路径：

```go
condition := func(messages []core.Message) bool {
    return strings.Contains(messages[len(messages)-1].Content, "计算")
}

conditionalChain := NewConditionalChain("router", condition, calcChain, chatChain)
```

### 4. ChainFactory

使用工厂模式简化链的创建：

```go
factory := NewChainFactory()

// 创建基本链
llmChain := factory.CreateLLMChain("my-chain", prompt, llm, tools)

// 创建 ReAct 链
reactChain := factory.CreateReActChain("react", llm, tools)

// 使用配置创建
config := ChainConfig{
    Name:          "config-chain",
    PromptTemplate: prompt,
    LLM:           llm,
    Tools:         tools,
}
chain := factory.CreateChainFromConfig(config)
```

## 使用示例

### 基本示例

```go
package main

import (
    "context"
    "fmt"
    "agents/chains"
    "agents/prompts"
    "agents/core"
)

func main() {
    // 创建 Mock LLM
    llm := &chains.MockLLM{
        responses: []string{"Hello! 我是AI助手。"},
        index:     0,
    }

    // 创建提示模板
    prompt := prompts.NewStringPromptTemplate("用户：{conversation}\n助手：")

    // 创建链
    chain := chains.NewLLMChain("chat", prompt, llm, []tools.Tool{})

    // 执行
    ctx := context.Background()
    messages := []core.Message{
        {Role: "user", Content: "你好"},
    }

    result, err := chain.Process(ctx, messages, []tools.Tool{})
    if err != nil {
        fmt.Printf("错误: %v\n", err)
        return
    }

    fmt.Printf("回复: %s\n", result)
}
```

### ReAct 示例

```go
package main

import (
    "context"
    "agents/chains"
    "agents/prompts"
    "agents/core"
    "agents/tools"
)

func main() {
    // 创建工具
    calcTool := chains.NewMockTool("calculator", "数学计算工具")
    tools := []tools.Tool{calcTool}

    // 创建 LLM
    llm := &chains.MockLLM{
        responses: []string{
            "Thought: 用户需要计算 2+3\nAction: calculator\nAction Input: {\"expression\": \"2+3\"}",
            "Thought: 已经得到计算结果\nFinal Answer: 2+3=5",
        },
        index: 0,
    }

    // 创建 ReAct 提示模板
    reactPrompt := prompts.NewReActPromptTemplate(tools)

    // 创建链
    chain := chains.NewLLMChain("react-chain", reactPrompt, llm, tools)

    // 执行
    ctx := context.Background()
    messages := []core.Message{
        {Role: "user", Content: "计算 2+3 的结果"},
    }

    result, err := chain.Process(ctx, messages, tools)
    if err != nil {
        fmt.Printf("错误: %v\n", err)
        return
    }

    fmt.Printf("结果: %s\n", result)
}
```

### 复杂组合示例

```go
package main

import (
    "context"
    "agents/chains"
    "agents/prompts"
    "agents/core"
    "strings"
)

func main() {
    // 创建子链
    sentimentChain := chains.NewMockChain("sentiment")
    keywordChain := chains.NewMockChain("keyword")

    // 创建并行链
    parallelChain := chains.NewParallelChain("analysis", []chains.Chain{
        sentimentChain,
        keywordChain,
    })

    // 创建条件链
    condition := func(messages []core.Message) bool {
        content := messages[len(messages)-1].Content
        return strings.Contains(content, "分析")
    }

    normalChain := chains.NewMockChain("normal")
    conditionalChain := chains.NewConditionalChain("router", condition, parallelChain, normalChain)

    // 创建顺序链
    sequentialChain := chains.NewSequentialChain("pipeline", []chains.Chain{
        conditionalChain,
        chains.NewMockChain("summarize"),
    })

    // 执行
    ctx := context.Background()
    messages := []core.Message{
        {Role: "user", Content: "分析这段文本的情绪和关键词"},
    }

    result, err := sequentialChain.Process(ctx, messages, []tools.Tool{})
    if err != nil {
        fmt.Printf("错误: %v\n", err)
        return
    }

    fmt.Printf("分析结果: %s\n", result)
}
```

## 扩展

### 自定义链

实现 `Chain` 接口创建自定义链：

```go
type CustomChain struct {
    name string
    // 其他字段
}

func (c *CustomChain) GetName() string {
    return c.name
}

func (c *CustomChain) Process(ctx context.Context, messages []core.Message, tools []_tools.Tool) (string, error) {
    // 自定义处理逻辑
    return "处理结果", nil
}
```

### LLM 适配器

使用 LLM 适配器桥接外部 LLM 实现：

```go
// 使用 Qwen LLM
qwenLLM := agents.llm.NewQwenLLM(config, "http://localhost:8000/v1/chat/completions")
adapter := chains.NewQwenLLMAdapter(config, "http://localhost:8000/v1/chat/completions")

// 使用 Mock LLM（测试）
mockLLM := &chains.MockLLM{responses: []string{"测试响应"}, index: 0}

// 使用 Simple LLM
simpleLLM := chains.NewSimpleLLMAdapter(config)
```

## 测试

运行测试：

```bash
go test ./chains/...
```

查看测试输出：

```bash
go test -v ./chains/...
```

## 注意事项

1. **ReAct 模式**: 需要 LLM 能够理解并生成符合 ReAct 格式的响应
2. **工具调用**: 确保工具实现了正确的接口
3. **错误处理**: 所有 `Process` 方法都可能返回错误，需要适当处理
4. **并发安全**: ParallelChain 使用 goroutine，需要注意资源管理
5. **内存管理**: 大型链可能消耗较多内存，建议合理设置超时和限制

## 相关组件

- `agents/prompts`: 提示模板系统
- `agents/tools`: 工具系统
- `agents/core`: 核心消息结构
- `agents/llm`: LLM 接口和实现
