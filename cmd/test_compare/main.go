// cmd/test_compare/main.go
//
// 多模型对比测试工具
// 用同一问题分别请求千问和 DeepSeek，对比回复差异
//
// 使用前设置环境变量：
//
//	export DASHSCOPE_API_KEY="sk-xxx"
//	export DEEPSEEK_API_KEY="sk-xxx"
//
// 运行：
//
//	go run ./cmd/test_compare/
package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"campus-market-ddd/pkg/llm"
)

func main() {
	// 测试问题
	question := "用一句话解释 Go 语言的并发模型"
	if len(os.Args) > 1 {
		question = strings.Join(os.Args[1:], " ")
	}

	fmt.Println("╔══════════════════════════════════════════════════════════╗")
	fmt.Println("║          多模型对比测试 — 同一问题 × 两个模型             ║")
	fmt.Println("╚══════════════════════════════════════════════════════════╝")
	fmt.Printf("\n📝 问题：%s\n\n", question)

	// 要对比的模型列表
	type modelEntry struct {
		provider string
		model    string
		label    string
	}

	models := []modelEntry{
		{provider: "qwen", model: "qwen-turbo", label: "千问 (qwen-turbo)"},
		{provider: "deepseek", model: "deepseek-chat", label: "DeepSeek (deepseek-chat)"},
	}

	systemPrompt := "你是Go语言专家。请用中文简洁准确地回答。"

	for _, entry := range models {
		fmt.Printf("━━━ %s ━━━\n", entry.label)

		client, err := llm.NewLLMClient(entry.provider, entry.model)
		if err != nil {
			fmt.Printf("❌ 初始化失败: %v\n\n", err)
			continue
		}

		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)

		start := time.Now()
		reply, err := client.Chat(ctx, systemPrompt, question)
		elapsed := time.Since(start)
		cancel()

		if err != nil {
			fmt.Printf("❌ 调用失败: %v\n\n", err)
			continue
		}

		fmt.Printf("⏱  耗时: %v\n", elapsed)
		fmt.Printf("💬 回复:\n%s\n\n", reply)
	}

	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Println("💡 提示：修改 configs/config.yaml 中 llm.provider 即可切换线上使用的模型")
}
