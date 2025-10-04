package chains

import (
	"github.com/CZwwww/agents/core"
	"github.com/CZwwww/agents/prompts"
)

// ChainFactory 链工厂
type ChainFactory struct{}

// NewChainFactory 创建链工厂
func NewChainFactory() *ChainFactory {
	return &ChainFactory{}
}

// CreateLLMChain 创建LLM链
func (f *ChainFactory) CreateLLMChain(name string, prompt prompts.PromptTemplate, llm LLM, tools []core.Tool) Chain {
	return NewLLMChain(name, prompt, llm, tools)
}

// CreateSequentialChain 创建顺序链
func (f *ChainFactory) CreateSequentialChain(name string, chains []Chain) Chain {
	return NewSequentialChain(name, chains)
}

// CreateParallelChain 创建并行链
func (f *ChainFactory) CreateParallelChain(name string, chains []Chain) Chain {
	return NewParallelChain(name, chains)
}

// CreateConditionalChain 创建条件链
func (f *ChainFactory) CreateConditionalChain(name string, condition func([]core.Message) bool, trueChain, falseChain Chain) Chain {
	return NewConditionalChain(name, condition, trueChain, falseChain)
}

// CreateReActChain 创建ReAct链
func (f *ChainFactory) CreateReActChain(name string, llm LLM, tools []core.Tool) Chain {
	// 创建ReAct提示模板
	reactPrompt := prompts.NewReActPromptTemplate(tools)

	// 创建LLM链
	return NewLLMChain(name, reactPrompt, llm, tools)
}

// ChainConfig 链配置
type ChainConfig struct {
	Name           string
	PromptTemplate prompts.PromptTemplate
	LLM            LLM
	Tools          []core.Tool
}

// CreateChainFromConfig 从配置创建链
func (f *ChainFactory) CreateChainFromConfig(config ChainConfig) Chain {
	return NewLLMChain(config.Name, config.PromptTemplate, config.LLM, config.Tools)
}

// ReActChainConfig ReAct链配置
type ReActChainConfig struct {
	Name     string
	LLM      LLM
	Tools    []core.Tool
	MaxSteps int
}

// 创建ReAct链（带配置）
func (f *ChainFactory) CreateReActChainWithConfig(config ReActChainConfig) Chain {
	// 创建ReAct提示模板
	reactPrompt := prompts.NewReActPromptTemplate(config.Tools)

	// 设置最大步骤数
	if config.MaxSteps > 0 {
		reactPrompt.SetMaxSteps(config.MaxSteps)
	}

	// 创建LLM链
	return NewLLMChain(config.Name, reactPrompt, config.LLM, config.Tools)
}
