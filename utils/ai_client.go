package utils

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// OllamaConfig Ollama配置（可从配置文件读取，这里先定义结构体）
var OllamaConfig = struct {
	BaseURL      string        // Ollama服务地址，如 http://127.0.0.1:11434
	Timeout      time.Duration // 请求超时时间
	DefaultModel string        // 默认模型名称，如 llama3、qwen:7b
}{
	BaseURL:      "http://172.168.1.58:7399", // 默认本地Ollama地址
	Timeout:      30 * time.Second,           // 默认30秒超时
	DefaultModel: "llama3",                   // 默认使用llama3模型
}

// OllamaChatRequest Ollama API请求结构体
type OllamaChatRequest struct {
	Model string `json:"model"` // 模型名称
	//Messages []OllamaChatMessage    `json:"messages"`          // 对话消息列表
	Stream bool `json:"stream"` // 是否流式返回（这里关闭，用同步返回）
	//Options  map[string]interface{} `json:"options,omitempty"` // 模型参数（温度、top_p等）
	Prompt string `json:"prompt"`
}

// OllamaChatMessage 对话消息结构体
type OllamaChatMessage struct {
	Role    string `json:"role"`    // 角色：user/assistant/system
	Content string `json:"content"` // 消息内容
}

// OllamaChatResponse Ollama API响应结构体
type OllamaChatResponse struct {
	Model      string    `json:"model"`
	CreatedAt  time.Time `json:"created_at"`
	Response   string    `json:"response"`
	Done       bool      `json:"done"`
	DoneReason string    `json:"done_reason"`
}

// AIChat 通用AI对话方法（适配Ollama接口）
// prompt: 用户输入的提示词
// return: 模型回复内容/错误信息
func AIChat(prompt string) (string, error) {
	// 调用带模型参数的重载方法，使用默认模型
	return AIChatWithModel(prompt, OllamaConfig.DefaultModel)
}

// AIChatWithModel 带模型指定的AI对话方法（供需要自定义模型的场景）
// prompt: 用户提示词
// model: 模型名称（如 llama3、qwen:7b、gemma:2b）
// return: 模型回复/错误
func AIChatWithModel(prompt string, model string) (string, error) {
	// 1. 参数校验
	if prompt == "" {
		return "", errors.New("提示词不能为空")
	}
	if model == "" {
		model = OllamaConfig.DefaultModel // 兜底使用默认模型
	}
	if OllamaConfig.BaseURL == "" {
		return "", errors.New("Ollama基础地址未配置")
	}

	// 2. 构造请求体
	//reqBody := OllamaChatRequest{
	//	Model:  model,
	//	Stream: false, // 关闭流式，同步返回结果
	//	Messages: []OllamaChatMessage{
	//		{
	//			Role:    "user",
	//			Content: prompt,
	//		},
	//	},
	//	// 可选：设置模型参数（根据需求调整）
	//	Options: map[string]interface{}{
	//		"temperature": 0.7, // 温度：0-1，越低越精准
	//		"top_p":       0.9,
	//		"max_tokens":  512, // 最大生成token数
	//	},
	//}
	reqBody := OllamaChatRequest{
		Model:  model,
		Stream: false, // 关闭流式，同步返回结果
		Prompt: prompt,
	}

	// 3. 序列化为JSON
	reqJson, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("请求体序列化失败：%w", err)
	}

	// 4. 构建HTTP请求
	req, err := http.NewRequest("POST", fmt.Sprintf("%s/api/generate", OllamaConfig.BaseURL), bytes.NewBuffer(reqJson))
	if err != nil {
		return "", fmt.Errorf("构建请求失败：%w", err)
	}
	req.Header.Set("Content-Type", "application/json; charset=utf-8")

	// 5. 发送请求（带超时）
	client := &http.Client{Timeout: OllamaConfig.Timeout}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("调用Ollama接口失败：%w", err)
	}
	defer resp.Body.Close() // 确保响应体关闭

	// 6. 校验响应状态码
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("Ollama接口返回异常状态码：%d", resp.StatusCode)
	}

	// 7. 解析响应体
	var respData OllamaChatResponse
	if err := json.NewDecoder(resp.Body).Decode(&respData); err != nil {
		return "", fmt.Errorf("响应体解析失败：%w", err)
	}

	// 8. 校验返回结果
	if !respData.Done {
		return "", errors.New(respData.DoneReason)
	}

	// 9. 返回清洗后的内容（去除首尾空格）
	return TrimSpace(respData.Response), nil
}

// TrimSpace 通用字符串首尾空格清洗（辅助方法）
func TrimSpace(s string) string {
	return fmt.Sprintf("%s", strings.TrimSpace(s))
}
