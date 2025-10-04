package tools

import (
	"context"
	"fmt"
	"strconv"
	"strings"
)

// ToolInput 工具输入参数
type ToolInput struct {
	Name  string                 `json:"name"`
	Args  map[string]interface{} `json:"args"`
	Input string                 `json:"input,omitempty"`
}

// ToolOutput 工具输出结果
type ToolOutput struct {
	Content string                 `json:"content"`
	Data    map[string]interface{} `json:"data,omitempty"`
	Error   error                  `json:"error,omitempty"`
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

// BaseTool 工具基础实现
type BaseTool struct {
	name        string
	description string
	schema      map[string]interface{}
}

// NewBaseTool 创建基础工具
func NewBaseTool(name, description string, schema map[string]interface{}) *BaseTool {
	return &BaseTool{
		name:        name,
		description: description,
		schema:      schema,
	}
}

// Name 获取工具名称
func (t *BaseTool) Name() string {
	return t.name
}

// Description 获取工具描述
func (t *BaseTool) Description() string {
	return t.description
}

// GetSchema 获取工具模式
func (t *BaseTool) GetSchema() map[string]interface{} {
	return t.schema
}

// CalculatorTool 计算器工具
type CalculatorTool struct {
	*BaseTool
}

// NewCalculatorTool 创建计算器工具
func NewCalculatorTool() *CalculatorTool {
	return &CalculatorTool{
		BaseTool: NewBaseTool("calculator", "执行数学计算", map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"expression": map[string]interface{}{
					"type":        "string",
					"description": "数学表达式，如 '2+3*4'",
				},
			},
			"required": []string{"expression"},
		}),
	}
}

// Execute 执行计算
func (t *CalculatorTool) Execute(ctx context.Context, input ToolInput) (ToolOutput, error) {
	expression, ok := input.Args["expression"].(string)
	if !ok {
		return ToolOutput{}, fmt.Errorf("缺少必需的参数 'expression'")
	}

	result, err := t.evaluateExpression(expression)
	if err != nil {
		return ToolOutput{
			Content: fmt.Sprintf("计算错误: %v", err),
			Error:   err,
		}, nil
	}

	return ToolOutput{
		Content: fmt.Sprintf("%s = %v", expression, result),
		Data: map[string]interface{}{
			"expression": expression,
			"result":     result,
		},
	}, nil
}

// evaluateExpression 评估数学表达式
func (t *CalculatorTool) evaluateExpression(expr string) (float64, error) {
	// 简单的表达式评估器
	// 这里实现一个基本的四则运算计算器
	expr = strings.ReplaceAll(expr, " ", "")

	// 处理括号
	for strings.Contains(expr, "(") {
		start := strings.LastIndex(expr, "(")
		end := strings.Index(expr[start:], ")") + start
		if end <= start {
			return 0, fmt.Errorf("括号不匹配")
		}

		subExpr := expr[start+1 : end]
		subResult, err := t.evaluateSimple(subExpr)
		if err != nil {
			return 0, err
		}

		expr = expr[:start] + fmt.Sprintf("%.6f", subResult) + expr[end+1:]
	}

	return t.evaluateSimple(expr)
}

// evaluateSimple 评估简单表达式（无括号）
func (t *CalculatorTool) evaluateSimple(expr string) (float64, error) {
	// 处理乘除法
	for {
		mulIndex := strings.Index(expr, "*")
		divIndex := strings.Index(expr, "/")

		if mulIndex == -1 && divIndex == -1 {
			break
		}

		opIndex := mulIndex
		op := "*"
		if divIndex != -1 && (mulIndex == -1 || divIndex < mulIndex) {
			opIndex = divIndex
			op = "/"
		}

		left, right, err := t.getOperands(expr, opIndex)
		if err != nil {
			return 0, err
		}

		var result float64
		switch op {
		case "*":
			result = left * right
		case "/":
			if right == 0 {
				return 0, fmt.Errorf("除零错误")
			}
			result = left / right
		}

		expr = fmt.Sprintf("%.6f", result) + expr[opIndex+1+len(fmt.Sprintf("%.6f", right)):]
	}

	// 处理加减法
	for {
		addIndex := strings.Index(expr, "+")
		subIndex := strings.Index(expr, "-")

		// 跳过开头的负号
		if subIndex == 0 {
			subIndex = strings.Index(expr[1:], "-") + 1
		}

		if addIndex == -1 && subIndex == -1 {
			break
		}

		opIndex := addIndex
		op := "+"
		if subIndex != -1 && (addIndex == -1 || subIndex < addIndex) {
			opIndex = subIndex
			op = "-"
		}

		left, right, err := t.getOperands(expr, opIndex)
		if err != nil {
			return 0, err
		}

		var result float64
		switch op {
		case "+":
			result = left + right
		case "-":
			result = left - right
		}

		expr = fmt.Sprintf("%.6f", result) + expr[opIndex+1+len(fmt.Sprintf("%.6f", right)):]
	}

	return strconv.ParseFloat(expr, 64)
}

// getOperands 获取操作数
func (t *CalculatorTool) getOperands(expr string, opIndex int) (float64, float64, error) {
	// 获取左操作数
	leftStr := ""
	for i := opIndex - 1; i >= 0; i-- {
		char := expr[i]
		if (char >= '0' && char <= '9') || char == '.' {
			leftStr = string(char) + leftStr
		} else {
			break
		}
	}

	// 获取右操作数
	rightStr := ""
	for i := opIndex + 1; i < len(expr); i++ {
		char := expr[i]
		if (char >= '0' && char <= '9') || char == '.' {
			rightStr += string(char)
		} else {
			break
		}
	}

	if leftStr == "" || rightStr == "" {
		return 0, 0, fmt.Errorf("无效的表达式")
	}

	left, err := strconv.ParseFloat(leftStr, 64)
	if err != nil {
		return 0, 0, fmt.Errorf("无效的左操作数: %s", leftStr)
	}

	right, err := strconv.ParseFloat(rightStr, 64)
	if err != nil {
		return 0, 0, fmt.Errorf("无效的右操作数: %s", rightStr)
	}

	return left, right, nil
}

// WeatherTool 天气工具
type WeatherTool struct {
	*BaseTool
}

// NewWeatherTool 创建天气工具
func NewWeatherTool() *WeatherTool {
	return &WeatherTool{
		BaseTool: NewBaseTool("weather", "查询天气信息", map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"city": map[string]interface{}{
					"type":        "string",
					"description": "城市名称",
				},
			},
			"required": []string{"city"},
		}),
	}
}

// Execute 执行天气查询
func (t *WeatherTool) Execute(ctx context.Context, input ToolInput) (ToolOutput, error) {
	city, ok := input.Args["city"].(string)
	if !ok {
		return ToolOutput{}, fmt.Errorf("缺少必需的参数 'city'")
	}

	// 模拟天气数据
	weatherData := t.getMockWeatherData(city)

	return ToolOutput{
		Content: weatherData,
		Data: map[string]interface{}{
			"city":    city,
			"weather": weatherData,
		},
	}, nil
}

// getMockWeatherData 获取模拟天气数据
func (t *WeatherTool) getMockWeatherData(city string) string {
	weatherMap := map[string]string{
		"北京": "北京当前天气为晴朗，温度为20°C，风速为微风。",
		"上海": "上海今天天气是多云，温度为25°C，湿度较高。",
		"广州": "广州今日天气晴朗，温度为28°C，适合出行。",
		"深圳": "深圳今天天气晴朗，温度为26°C，空气质量良好。",
		"杭州": "杭州今天天气多云转晴，温度为22°C。",
		"成都": "成都今日天气阴天，温度为18°C，可能有小雨。",
		"西安": "西安今天天气晴朗，温度为15°C，早晚较凉。",
		"武汉": "武汉今日天气多云，温度为23°C，湿度适中。",
	}

	if weather, exists := weatherMap[city]; exists {
		return weather
	}

	return fmt.Sprintf("%s的天气信息：当前天气为晴朗，温度为22°C，适合出行。", city)
}
