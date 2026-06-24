package llm

import "fmt"

// NewLLMClient 工厂函数：根据 provider 创建不同的大模型客户端
//
// 使用示例：
//
//	// 使用千问
//	client, err := llm.NewLLMClient("qwen", "qwen-turbo")
//
//	// 使用 DeepSeek
//	client, err := llm.NewLLMClient("deepseek", "deepseek-chat")
//
// provider: "qwen" | "deepseek"
// model: 可选，留空则使用各 provider 的默认模型
func NewLLMClient(provider, model string) (LLMClient, error) {
	// 默认使用千问（兼容旧版无 llm 配置段的 config.yaml）
	if provider == "" {
		provider = "qwen"
	}

	switch provider {
	case "qwen":
		cfg := DefaultQwenConfig()
		if model != "" {
			cfg.Model = model
		}
		if cfg.APIKey == "" {
			return nil, fmt.Errorf("DASHSCOPE_API_KEY 环境变量未设置")
		}
		return NewQwenLLM(cfg), nil

	case "deepseek":
		cfg := DefaultDeepSeekConfig()
		if model != "" {
			cfg.Model = model
		}
		if cfg.APIKey == "" {
			return nil, fmt.Errorf("DEEPSEEK_API_KEY 环境变量未设置")
		}
		return NewDeepSeekLLM(cfg), nil

	default:
		return nil, fmt.Errorf("不支持的 LLM provider: %s（可选: qwen, deepseek）", provider)
	}
}
