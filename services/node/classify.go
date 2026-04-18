package node

import (
	"ai-flow-platform/utils"
	"errors"
	"fmt"
	"strings"
)

func init() {
	RegisterNode("classify", &ClassifyNode{})
}

type ClassifyNode struct{}

// Execute 原有节点执行逻辑（保留）
func (n *ClassifyNode) Execute(config *NodeConfig, ctx *ExecContext) error {
	input := ctx.Input["question"].(string)
	result, _ := utils.AIChat("对问题分类：" + input)
	ctx.Output["classify"] = result
	return nil
}

// IntentClassify 通用意图分类方法（供controller调用）
func IntentClassify(input, prompt, intentList, model string) (string, error) {
	// 参数校验
	if strings.TrimSpace(input) == "" {
		return "", errors.New("输入文本不能为空")
	}
	if strings.TrimSpace(prompt) == "" {
		prompt = "你是意图分类器，请从用户问题中判断属于哪个意图，只输出意图名称，不要输出其他内容。"
	}
	if strings.TrimSpace(intentList) == "" {
		return "", errors.New("可选意图列表不能为空")
	}

	// 构造最终提示词
	intentLines := strings.Split(intentList, "\n")
	cleanIntents := make([]string, 0, len(intentLines))
	for _, intent := range intentLines {
		if intent = strings.TrimSpace(intent); intent != "" {
			cleanIntents = append(cleanIntents, intent)
		}
	}
	if len(cleanIntents) == 0 {
		return "", errors.New("可选意图列表格式错误（需非空行）")
	}

	finalPrompt := fmt.Sprintf(`%s
可选意图列表：%s
用户输入的问题：%s`,
		prompt, strings.Join(cleanIntents, ","), input)

	// 调用带模型的AI对话方法
	result, err := utils.AIChatWithModel(finalPrompt, model)
	if err != nil {
		return "", errors.New("大模型调用失败：" + err.Error())
	}

	// 结果校验
	result = strings.TrimSpace(result)
	intentExist := false
	for _, intent := range cleanIntents {
		if result == intent {
			intentExist = true
			break
		}
	}
	if !intentExist {
		result = "其他"
	}

	return result, nil
}

// 兼容原有无模型参数的调用
func IntentClassifyV1(input, prompt, intentList string) (string, error) {
	return IntentClassify(input, prompt, intentList, "")
}
