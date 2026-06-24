package llm

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/sashabaranov/go-openai"
)

// DeepSeekLLM DeepSeek 大模型客户端（OpenAI 兼容协议）
type DeepSeekLLM struct {
	client *openai.Client
	model  string
}

// DeepSeekConfig DeepSeek 配置
type DeepSeekConfig struct {
	APIKey  string // 从环境变量 DEEPSEEK_API_KEY 读取
	Model   string // 模型名：deepseek-chat / deepseek-reasoner
	BaseURL string // API 端点
}

// DefaultDeepSeekConfig 从环境变量读取默认配置
// DeepSeek 也是 OpenAI 兼容的，BaseURL 不同而已
func DefaultDeepSeekConfig() DeepSeekConfig {
	return DeepSeekConfig{
		APIKey:  os.Getenv("DEEPSEEK_API_KEY"),
		Model:   "deepseek-chat",
		BaseURL: "https://api.deepseek.com/v1",
	}
}

// NewDeepSeekLLM 创建 DeepSeek 客户端
func NewDeepSeekLLM(cfg DeepSeekConfig) *DeepSeekLLM {
	if cfg.APIKey == "" {
		panic("DEEPSEEK_API_KEY 环境变量未设置")
	}
	clientConf := openai.DefaultConfig(cfg.APIKey)
	clientConf.BaseURL = cfg.BaseURL
	return &DeepSeekLLM{
		client: openai.NewClientWithConfig(clientConf),
		model:  cfg.Model,
	}
}

// Chat 单轮对话（实现 LLMClient 接口）
func (l *DeepSeekLLM) Chat(ctx context.Context, systemPrompt, userMessage string) (string, error) {
	messages := []openai.ChatCompletionMessage{}
	if systemPrompt != "" {
		messages = append(messages, openai.ChatCompletionMessage{
			Role: openai.ChatMessageRoleSystem, Content: systemPrompt,
		})
	}
	messages = append(messages, openai.ChatCompletionMessage{
		Role: openai.ChatMessageRoleUser, Content: userMessage,
	})

	resp, err := l.client.CreateChatCompletion(ctx, openai.ChatCompletionRequest{
		Model: l.model, Messages: messages, Temperature: 0.7, MaxTokens: 2000,
	})
	if err != nil {
		return "", fmt.Errorf("DeepSeek API调用失败: %w", err)
	}
	if len(resp.Choices) == 0 {
		return "", fmt.Errorf("DeepSeek返回空结果")
	}
	return resp.Choices[0].Message.Content, nil
}

// ChatStream 流式对话（实现 LLMClient 接口）
func (l *DeepSeekLLM) ChatStream(ctx context.Context, systemPrompt, userMessage string) (<-chan string, <-chan error) {
	contentCh := make(chan string, 100)
	errCh := make(chan error, 1)

	go func() {
		defer close(contentCh)
		defer close(errCh)

		messages := []openai.ChatCompletionMessage{}
		if systemPrompt != "" {
			messages = append(messages, openai.ChatCompletionMessage{
				Role: openai.ChatMessageRoleSystem, Content: systemPrompt,
			})
		}
		messages = append(messages, openai.ChatCompletionMessage{
			Role: openai.ChatMessageRoleUser, Content: userMessage,
		})

		stream, err := l.client.CreateChatCompletionStream(ctx, openai.ChatCompletionRequest{
			Model: l.model, Messages: messages, Stream: true,
		})
		if err != nil {
			errCh <- err
			return
		}
		defer stream.Close()

		for {
			response, err := stream.Recv()
			if err != nil {
				if err == io.EOF {
					return
				}
				errCh <- err
				return
			}
			if len(response.Choices) > 0 {
				contentCh <- response.Choices[0].Delta.Content
			}
		}
	}()

	return contentCh, errCh
}

// 编译期验证 DeepSeekLLM 实现了 LLMClient 接口
var _ LLMClient = (*DeepSeekLLM)(nil)
