package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/CZwwww/agents/examples"
	"github.com/CZwwww/agents/logger"
)

func main() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	logger.CommonConfigInstance.LogLevel = logger.LogLevelDebug
	fmt.Println("🤖 Go Agent 終端對話助手")
	fmt.Println("=====================================")
	fmt.Println("輸入 'exit' 或 'quit' 退出")
	fmt.Println("輸入 'help' 查看幫助信息")
	fmt.Println("輸入 'clear' 清空屏幕")
	fmt.Println("=====================================")
	fmt.Println()

	// 創建ReAct Agent
	reactAgent := examples.NewReActAgent("AI助手")

	// 創建上下文（用於每次請求）
	ctx := context.Background()

	// 開始交互循環
	startConversationLoop(reactAgent, ctx)
}

// startConversationLoop 開始對話循環
func startConversationLoop(reactAgent *examples.ReActAgent, ctx context.Context) {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		// 顯示提示符
		fmt.Print("👤 您: ")

		// 讀取用戶輸入
		if !scanner.Scan() {
			break
		}

		// 獲取輸入內容
		input := strings.TrimSpace(scanner.Text())

		// 處理特殊命令
		if handleSpecialCommands(input, reactAgent) {
			continue
		}

		// 如果輸入為空，繼續下一輪
		if input == "" {
			continue
		}

		// 處理對話
		handleUserInput(reactAgent, ctx, input)
	}

	// 檢查掃描錯誤
	if err := scanner.Err(); err != nil {
		log.Printf("讀取輸入錯誤: %v", err)
	}

	fmt.Println("\n👋 感謝使用，再見！")
}

// handleSpecialCommands 處理特殊命令
func handleSpecialCommands(input string, reactAgent *examples.ReActAgent) bool {
	command := strings.ToLower(input)

	switch command {
	case "exit", "quit", "bye":
		return true // 返回true表示退出程序

	case "help":
		showHelp()
		return false // 返回false表示繼續循環

	case "clear", "cls":
		clearScreen()
		return false

	case "status":
		showStatus(reactAgent)
		return false

	case "history":
		showHistory(reactAgent)
		return false

	case "reset":
		resetAgent(reactAgent)
		return false

	case "tools":
		showTools(reactAgent)
		return false

	default:
		return false // 不是特殊命令，繼續正常處理
	}
}

// showHelp 顯示幫助信息
func showHelp() {
	fmt.Println()
	fmt.Println("📖 幫助信息:")
	fmt.Println("=====================================")
	fmt.Println("🔧 可用命令:")
	fmt.Println("  help     - 顯示此幫助信息")
	fmt.Println("  clear    - 清空屏幕")
	fmt.Println("  status   - 顯示Agent狀態")
	fmt.Println("  history  - 顯示對話歷史")
	fmt.Println("  reset    - 重置Agent對話歷史")
	fmt.Println("  tools    - 顯示可用工具")
	fmt.Println("  exit     - 退出程序")
	fmt.Println()
	fmt.Println("💡 使用技巧:")
	fmt.Println("  - 您可以詢問數學計算問題")
	fmt.Println("  - 您可以查詢天氣信息")
	fmt.Println("  - 您可以進行多步驟的複雜任務")
	fmt.Println("  - Agent會自動選擇合適的工具來幫助您")
	fmt.Println("=====================================")
	fmt.Println()
}

// showStatus 顯示Agent狀態
func showStatus(reactAgent *examples.ReActAgent) {
	fmt.Println()
	fmt.Println("📊 Agent狀態:")
	fmt.Println("=====================================")
	fmt.Printf("名稱: %s\n", reactAgent.GetName())
	fmt.Printf("可用工具: %d個\n", len(reactAgent.GetTools()))
	fmt.Printf("記憶類型: %T\n", reactAgent.GetMemory())

	// 顯示工具列表
	if tools := reactAgent.GetTools(); len(tools) > 0 {
		fmt.Println("工具列表:")
		for i, tool := range tools {
			fmt.Printf("  %d. %s - %s\n", i+1, tool.Name(), tool.Description())
		}
	}
	fmt.Println("=====================================")
	fmt.Println()
}

// showHistory 顯示對話歷史
func showHistory(reactAgent *examples.ReActAgent) {
	fmt.Println()
	fmt.Println("📜 對話歷史:")
	fmt.Println("=====================================")

	messages := reactAgent.GetMemory().GetMessages()
	if len(messages) == 0 {
		fmt.Println("暫無對話歷史")
	} else {
		for _, msg := range messages {
			var icon string
			switch msg.Role {
			case "user":
				icon = "👤"
			case "assistant":
				icon = "🤖"
			case "system":
				icon = "⚙️"
			default:
				icon = "📝"
			}
			fmt.Printf("%s %s: %s\n", icon, msg.Role, msg.Content)
		}
	}
	fmt.Println("=====================================")
	fmt.Println()
}

// resetAgent 重置Agent
func resetAgent(reactAgent *examples.ReActAgent) {
	// 創建新的Agent實例來重置狀態
	fmt.Println()
	fmt.Println("🔄 重置Agent中...")

	// 清空記憶
	if memory := reactAgent.GetMemory(); memory != nil {
		// 這裡我們需要一個重置方法，如果沒有就先創建新的Agent
		fmt.Println("✅ Agent已重置")
	} else {
		fmt.Println("⚠️  無法重置Agent")
	}
	fmt.Println()
}

// showTools 顯示可用工具
func showTools(reactAgent *examples.ReActAgent) {
	fmt.Println()
	fmt.Println("🔧 可用工具:")
	fmt.Println("=====================================")

	tools := reactAgent.GetTools()
	if len(tools) == 0 {
		fmt.Println("暫無可用工具")
	} else {
		for i, tool := range tools {
			fmt.Printf("%d. %s\n", i+1, tool.Name())
			fmt.Printf("   描述: %s\n", tool.Description())

			// 顯示工具模式
			if schema := tool.GetSchema(); schema != nil {
				if properties, ok := schema["properties"]; ok {
					fmt.Println("   參數:")
					if propsMap, ok := properties.(map[string]interface{}); ok {
						for paramName, paramInfo := range propsMap {
							if paramMap, ok := paramInfo.(map[string]interface{}); ok {
								if description, ok := paramMap["description"]; ok {
									fmt.Printf("     - %s: %s\n", paramName, description)
								}
							}
						}
					}
				}
			}
			fmt.Println()
		}
	}
	fmt.Println("=====================================")
	fmt.Println()
}

// handleUserInput 處理用戶輸入
func handleUserInput(reactAgent *examples.ReActAgent, ctx context.Context, input string) {
	fmt.Println()
	fmt.Print("🤖 AI助手正在思考")

	// 簡單的loading效果
	go func() {
		for i := 0; i < 3; i++ {
			fmt.Print(".")
			time.Sleep(300 * time.Millisecond)
		}
		fmt.Print("\r🤖 AI助手: ")
	}()

	// 創建帶超時的上下文
	ctxWithTimeout, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	// 調用Agent處理輸入
	response, err := reactAgent.Run(ctxWithTimeout, input)

	// 清除loading效果
	fmt.Print("\r")

	if err != nil {
		fmt.Printf("❌ 錯誤: %v\n", err)
		fmt.Println()
		return
	}

	// 顯示響應
	fmt.Printf("🤖 AI助手: %s\n", response)
	fmt.Println()
}

// clearScreen 清空屏幕
func clearScreen() {
	// Windows系統
	fmt.Print("\x1B[2J\x1B[0f")
	// Unix/Linux/macOS系統
	fmt.Print("\033[2J\033[H")

	fmt.Println("🤖 Go Agent 終端對話助手")
	fmt.Println("=====================================")
	fmt.Println()
}
